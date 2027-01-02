# URA Native Port — Architecture Design

**Status:** Initial design; source audit in progress  
**Source:** https://github.com/umaai-project/UmamusumeResponseAnalyzer  
**Target:** UmaJPVPN (Go 1.27.5, Wails v3, React 19, TypeScript)

## 1. Goal and parity contract

The target is 1:1 behavioral and feature parity, not C# source-level or binary compatibility. Language/runtime/UI change; protocol semantics, endpoint and DTO coverage, domain calculations, plugin capabilities, settings, routes, data behavior and user workflows must be accounted for.

Every source project, namespace, class, endpoint, DTO, analyzer, plugin feature, route, command, setting, dataset and workflow must be tracked in a source-to-target ledger. Each item has status: not-started, in-progress, ported, verified or blocked. Verified requires fixture/test evidence or a documented manual acceptance procedure. No source area may be silently omitted.

C# plugin binaries and the .NET SDK cannot be loaded by a Go process. Port their source-level contracts and behavior; binary compatibility is explicitly out of scope.

## 2. Audited source baseline

The checked-out URA repository currently has one .NET 10 host project and 2,860 C# files:

| Area | Files | Responsibility |
|---|---:|---|
| Gallop/ | 2,783 | Generated game API endpoint catalog and MessagePack DTO graph |
| TerminalGui/ | 24 | Host UI, workspaces, commands and input infrastructure |
| Plugin/ | 15 | Plugin contracts, loading, lifecycle, registrations, routes, WebSocket and fault isolation |
| Localization/ | 12 | Localized host resources |
| Entities/ | 11 | Domain/reference entities |
| Other host files | 15 | Program, Server, Database, Config, skill scoring/manager, updater, game helpers and installers |
| **Total** | **2,860** | Recount when upstream revision changes |

GameApi.g.cs currently contains 2,000 catalog initializer entries by textual count. This is an audit metric, not a verified unique endpoint count; normalize paths and detect aliases/duplicates before freezing the inventory.

The host repository does not include all installable plugin implementations. Audit the external plugin repository/packages separately. README feature bullets are not the full port scope.

Database.cs loads compressed .br reference datasets into an immutable in-memory snapshot. This is not evidence of a SQL packet-history database. Preserve that behavior; do not introduce SQLite without source-backed requirements.

## 3. Source semantics to preserve

### 3.1 HTTP and packet protocol

- POST /notify/request and POST /notify/response accept independent notifications.
- GET /notify/ping returns pong and proves listener reachability only.
- X-Hachimi-Game-Url identifies the game endpoint.
- X-Hachimi-Request-Id is required, exactly 32 hexadecimal characters in GUID-N format, and must not be the zero GUID.
- Metadata headers: X-Hachimi-sid, X-Hachimi-app-ver, X-Hachimi-res-ver, X-Hachimi-viewerid, X-Hachimi-device and X-Hachimi-device-subtype.
- Host dispatches each notification independently; it does not wait for the counterpart or combine packet bodies.
- Current host serializes complete notification dispatch callbacks. Preserve ordering/serialization unless source-backed tests prove a safe equivalent.
- Isolated requests/responses are valid. Correlation is opt-in for analyzers that need it; never use FIFO.
- The forwarding contract specifies correlation by (endpoint, RequestId), with at most eight pending requests per endpoint in the documented collector.
- HTTP success means this notification's dispatch completed; it does not imply a counterpart arrived or a remote plugin upload succeeded.
- Invalid/missing RequestId and incomplete bodies return HTTP 400. Unknown endpoints are ignored by the current dispatch path.
- MessagePack DTO projection is lazy and cached per DTO type within a notification. Projection failure is surfaced to handlers requesting that type without corrupting raw bytes.

The authoritative wire contract is source docs/packet-forwarding.md. Pin the exact source commit and test the forwarder and host together. Do not guess compression direction or decompress twice.

### 3.2 Plugin contract

Source PluginContracts.cs exposes plugin initialization, start/configuration/disposal; Request/Response analyzer kinds; Exact/Wildcard/Regex endpoint patterns; typed invocations with endpoint, payload and game headers; registration priority; HTTP and WebSocket routes; plugin availability; background failure reporting. PluginManager adds lifecycle gates, callback leases, deterministic snapshots, package validation, metadata/repository operations and fault isolation.

The Go contract must preserve all of these capabilities. A single endpoint-to-callback map is insufficient.

### 3.3 Domain and reference data

Port every host and plugin calculation. Preserve .br dataset meaning, updater/version behavior and immutable snapshot semantics. Skill scoring, discounts/rounding, status conversion, course factors, champion-meeting data, names and events need differential fixtures. Never replace executable source formulas with an approximation from README prose.

## 4. Proposed target architecture

The analyzer is an independently composed subsystem inside the UmaJPVPN process. VPN connect/disconnect must not start, stop or reset packet capture.

~~~mermaid
flowchart TB
  Game[Game + Hachimi forwarder] -->|HTTP notifications| Receiver[URA HTTP Receiver]
  Receiver --> Protocol[Protocol validation]
  Protocol --> Queue[Bounded serialized dispatch]
  Queue --> Catalog[Generated endpoint catalog]
  Catalog --> Dispatcher[Typed analyzer dispatcher]
  Dispatcher --> Builtins[Native Go feature modules]
  Dispatcher --> Plugins[Plugin runtime]
  Dispatcher --> Correlation[Request correlation store]
  Builtins --> Domain[URA domain + reference data]
  Plugins --> Domain
  Domain --> ReadModels[Feature read models]
  ReadModels --> Wails[Wails Analyzer facade]
  Wails --> React[React Analyzer UI]
  Receiver --> Diagnostics[Metrics + diagnostics]
  Dispatcher --> Diagnostics
  VPN[Existing VPN service] -. independent lifecycle .- Wails
~~~

### 4.1 Package boundaries

| Package | Responsibility |
|---|---|
| internal/ura/lifecycle | Analyzer startup/readiness/shutdown and independent context |
| internal/ura/transport | HTTP listener, routes, body limits, status codes and bind config |
| internal/ura/protocol | Hachimi headers, RequestId, URL/path parsing and packet envelope |
| internal/ura/catalog | Generated endpoint path/type catalog and source revision |
| internal/ura/dispatch | Serialized dispatch, registration matching, lazy DTO projection/cache and fault isolation |
| internal/ura/correlation | Bounded correlation by endpoint + RequestId; no FIFO |
| internal/ura/gallop | MessagePack-compatible DTOs and nested Gallop types |
| internal/ura/domain | Entities, business rules and calculations |
| internal/ura/data | .br datasets, validation, immutable snapshots and updater |
| internal/ura/plugins | Plugin contracts, registry, lifecycle, capabilities, routes, WebSocket and fault state |
| internal/ura/features | Ported analyzer modules organized by source plugin/feature |
| internal/ura/diagnostics | Counters, endpoint activity, structured logs and redaction |
| internal/app | Thin Wails facade; typed queries/actions/events only |
| frontend/src/features/analyzer | React views, settings, query state and diagnostics |

Do not put analyzer logic in internal/app or couple it to VPN state. main.go composes both services and their independent lifetimes.

### 4.2 Packet flow

1. Validate method/path, content length, body limit and required headers.
2. Validate non-zero GUID-N RequestId and parse canonical game URL into endpoint path.
3. Create immutable envelope: kind, endpoint, raw MessagePack bytes, headers and receive timestamp.
4. Use bounded backpressure while preserving serialized callback semantics. Do not silently drop accepted notifications. If overload rejection is unavoidable, return an explicit retryable status and count it.
5. Resolve endpoint from generated catalog; preserve source unknown-endpoint behavior.
6. Run matching handlers in source-compatible order/priority. Decode DTOs lazily and memoize each requested DTO type per notification.
7. Analyzer modules independently update state/read models or correlate packets by endpoint + RequestId.
8. Wails emits typed/coarse-grained events. Frontend never decodes packets or runs domain calculations.

### 4.3 DTO and MessagePack strategy

Generate Go DTOs from the complete source inventory, preserving integer/string keys, nested types, nullability, enums, custom formatters and unknown-field behavior. Maintain source-to-Go mapping metadata with source path/type, target type, key layout and parity status. Do not decode every DTO for every packet. Raw bytes remain available to controlled diagnostics/fixtures. Compression follows the pinned forwarding contract exactly.

### 4.4 Plugin migration

1. Inventory every plugin package/revision and map source classes, analyzers, routes, UI, settings and dependencies.
2. Implement the complete typed Go host contract: lifecycle, Request/Response registrations, Exact/Wildcard/Regex matching, priority, availability, configuration, routes, WebSocket, diagnostics and fault isolation.
3. Port official and in-scope community plugin implementations as native modules, preserving source identity and behavior.
4. Evaluate a versioned cross-platform WASM/WASI ABI for third-party extensions, with explicit host capabilities and declarative UI contributions. This is a replacement ABI, not C# binary compatibility. Validate route/WebSocket and long-running-task semantics before freezing it.
5. Do not default to Go's native plugin package; its platform/toolchain constraints conflict with Linux/Windows/macOS support.
6. A plugin is complete only when behavior, configuration, outputs and failure modes have parity tests.

### 4.5 Data and persistence

Keep separate: (a) source .br reference datasets and updater; (b) in-memory analyzer state/correlation; (c) durable user records/settings. Add durable storage only where the source audit or explicit product requirement needs it. Do not assume SQL or add SQLite by default. Packet dumps are opt-in, bounded, age-limited and redacted.

### 4.6 Wails/React boundary

Expose typed methods for listener/plugin status, feature queries, settings and user-initiated data management. Publish typed events for receiver state, endpoint activity, analyzer results and plugin lifecycle. Provide snapshots plus incremental events for UI recovery. Map every source workspace/workflow to React; plugin UI uses a safe declarative contribution schema, never arbitrary injected frontend code. Keep event frequency and payload sizes bounded.

## 5. Lifecycle, status and failure model

Suggested lifecycle: Stopped → Starting → Listening → Degraded → Stopping → Stopped.

Listening means socket bound; Receiving means a valid notification arrived; Analyzing means a handler completed. Keep these distinct; /notify/ping only proves listener reachability. Startup policy for required datasets must match source behavior. One plugin/analyzer failure must not corrupt unrelated handlers. Shutdown stops intake, drains/cancels queued work according to source semantics, stops plugins and closes WebSockets. Analyzer lifecycle is independent of VPN and window minimize/restore.

## 6. Security and resource limits

- Default bind 127.0.0.1; LAN binding requires explicit opt-in and warning.
- Bound body size, queue capacity, correlation state and dataset decompression.
- Treat packet bytes, URLs, game IDs and plugin output as untrusted.
- Never log sid, viewer ID, credentials or full payloads by default.
- Packet export/debug capture is explicit, user initiated and retention limited.
- Plugin capabilities are least-privilege and auditable; no arbitrary plugin code in the UI process.
- Listener routes do not modify VPN routing or host configuration.

## 7. Verification gates

Generate inventories for C# types/members; endpoint paths and DTO pairs; every DTO/key/formatter; plugin contracts/registrations/routes/WebSocket/lifecycle/config; feature implementations/workspaces/commands/settings/localization; external plugin packages; datasets and updater rules. Diff inventories on upstream changes.

Use identical sanitized fixtures against URA and Go and compare normalized outputs for MessagePack, endpoint resolution, dispatch order, errors, RequestId edge cases, all calculations, plugin lifecycle/routes/fault isolation, data loading and UI result models. Record source commit and fixture provenance.

Acceptance requires no unexplained inventory omissions; every in-scope item verified or explicitly blocked; protocol/domain parity fixtures; correct RequestId correlation; intact VPN/Hachimi/independent plugins; Linux/Windows/macOS builds; and documentation reflecting actual coverage.

## 8. Open audit questions

- Full external plugin repository/package list and exact revisions.
- Plugin-owned durable state beyond reference datasets and in-memory correlation.
- Complete plugin UI workspace, command, route and WebSocket schemas.
- MessagePack formatter edge cases and compression behavior across forwarder + host.
- Bundled/downloaded datasets, versions and startup requirements.
- Whether WASM/WASI can represent every extension capability.
- Unique endpoint count after path normalization and duplicate analysis.

## 9. Source references

- Server.cs: HTTP routes, header validation, serialized dispatch, endpoint lookup, lazy projection and invocation.
- Plugin/PluginContracts.cs and PluginManager*.cs: contracts, loading, lifecycle, registrations and fault handling.
- Gallop/Endpoints/GameApi.g.cs: generated endpoint catalog.
- Database.cs: compressed reference data and immutable snapshot.
- Config.cs and Program.cs: configuration, startup order and host lifecycle.
- docs/packet-forwarding.md: authoritative notification contract.
- README.md: user workflows/features, not complete scope.

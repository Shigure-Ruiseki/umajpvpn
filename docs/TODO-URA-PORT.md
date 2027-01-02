# TODO: Full 1:1 behavioral port of UmamusumeResponseAnalyzer

## Goal

Port the complete behavior and feature set of [UmamusumeResponseAnalyzer](https://github.com/umaai-project/UmamusumeResponseAnalyzer) into UmaJPVPN as native Go + React/Wails. No separate .NET host process.

This is a 1:1 behavioral port, not a selective reimplementation. C# source and .NET binaries cannot be reused as Go code, but every in-scope source component must have a Go/Wails equivalent or an explicit blocker. Do not silently omit DTOs, endpoints, plugins, UI workflows, commands, settings, routes, datasets or calculations.

Architecture: [URA Native Architecture](architecture/URA-NATIVE-ARCHITECTURE.md).

## Repository constraints

- [ ] Enable GitHub Issues, then migrate this roadmap into linked phase-scoped Issues.
- [ ] Preserve VPN behavior; analyzer lifecycle is independent of VPN connect/disconnect.
- [ ] Preserve existing Hachimi setup and independent plugins; never overwrite game files.
- [ ] Pin URA source commit and forwarding contract for each audit/test baseline.
- [ ] Preserve GPL-3.0-only obligations and third-party notices.

## Phase 0 — Source inventory and parity ledger

- [ ] Generate inventory of all source projects, files, namespaces, classes, interfaces, enums, methods and properties.
- [ ] Record baseline: 2,860 C# files; recount when upstream revision changes.
- [ ] Inventory all 2,783 Gallop files, nested DTOs, MessagePack keys and custom formatters.
- [ ] Inventory GameApi.g.cs endpoint entries; normalize paths, detect duplicates and map request/response DTOs.
- [ ] Inventory host modules: Program, Server, Config, Database, entities, skill manager/scoring, updater, game helpers and installer behavior.
- [ ] Inventory plugin contracts, lifecycle, registration patterns, priorities, routes, WebSocket, settings and fault states.
- [ ] Enumerate every external plugin package/repository, source revision, dependencies and supported game versions.
- [ ] Inventory every UI workspace, command, hotkey, setting, localization resource and user workflow.
- [ ] Inventory reference datasets, schemas, versions, updater rules and startup requirements.
- [ ] Create source-to-target ledger with not-started, in-progress, ported, verified and blocked statuses; require evidence for verified.

## Phase 1 — Architecture and protocol

- [ ] Finalize docs/architecture/URA-NATIVE-ARCHITECTURE.md against source inventory.
- [ ] Implement independent analyzer lifecycle and Wails service composition.
- [ ] Implement POST /notify/request, POST /notify/response and GET /notify/ping.
- [ ] Validate Hachimi headers and non-zero GUID-N X-Hachimi-Request-Id.
- [ ] Preserve independent notification dispatch; HTTP layer does not wait for request/response pair.
- [ ] Preserve serialized dispatch and deterministic analyzer order.
- [ ] Resolve endpoints from generated source catalog.
- [ ] Preserve lazy MessagePack projection and per-notification DTO cache.
- [ ] Correlate by (endpoint, RequestId) only where required; never FIFO.
- [ ] Verify compression/body semantics against pinned forwarder + host source.
- [ ] Add body/header limits, bounded queue and explicit overload/backpressure.
- [ ] Default listener to loopback; LAN binding requires opt-in.
- [ ] Test malformed, missing, duplicate, out-of-order, unmatched and expired packets.

## Phase 2 — Complete Gallop catalog and DTO graph

- [ ] Port complete endpoint catalog, not just currently advertised features.
- [ ] Port every request/response DTO and nested type.
- [ ] Preserve MessagePack keys, nullability, enums, custom formatters and unknown-field behavior.
- [ ] Generate source-to-Go mapping metadata.
- [ ] Add golden MessagePack fixtures and decode parity tests for every DTO family.
- [ ] Verify endpoint normalization, aliases, duplicate paths and unknown endpoint behavior.
- [ ] Track source revision and regenerate/diff inventories on upstream changes.

## Phase 3 — Domain, reference data and persistence

- [ ] Port all entities and business rules.
- [ ] Preserve .br formats, loading, immutable snapshots and updater behavior.
- [ ] Port names/events/skills/planning/talent/factors/speciality/saddle/succession/course/champion-meeting data.
- [ ] Port every calculation with source fixtures and rounding/discount parity.
- [ ] Audit plugin-owned durable state before choosing storage; do not assume SQL.
- [ ] Add migrations only for state requiring durable storage.
- [ ] Test data version, integrity, decompression limits, update and recovery.

## Phase 4 — Complete plugin/analyzer migration

- [ ] Implement Go plugin contracts matching source lifecycle, capabilities and typed invocations.
- [ ] Implement Exact/Wildcard/Regex matching and priority/order semantics.
- [ ] Implement initialization/start/configuration/disposal and callback leases.
- [ ] Implement metadata, package validation, repository/update and dependency handling.
- [ ] Implement plugin HTTP routes and WebSocket routes.
- [ ] Implement availability checks, background failures and per-plugin/per-analyzer fault isolation.
- [ ] Port every in-scope official and community plugin, not only README examples.
- [ ] Preserve settings, outputs, UI contributions, edge cases and game/scenario variants.
- [ ] Evaluate cross-platform WASM/WASI ABI; .NET binaries are not binary-compatible.
- [ ] Test lifecycle, dispatch, routes, WebSocket, config and fault isolation for every plugin.

## Phase 5 — Complete UI/workflow migration

- [ ] Map every URA workspace and workflow to React/Wails.
- [ ] Port commands, hotkeys, settings pages, plugin config prompts and diagnostics.
- [ ] Implement typed Wails methods/events and recoverable snapshots.
- [ ] Implement safe declarative plugin UI contributions.
- [ ] Preserve localization coverage and fallback behavior.
- [ ] Port search/filter/sort/detail workflows where present in source.
- [ ] Add loading, empty, unavailable-data, unsupported-version and error states.
- [ ] Test every migrated frontend workflow.

## Phase 6 — Diagnostics, compatibility and release

- [ ] Distinguish listener reachable, packet received, validated, endpoint resolved, dispatched and analyzed.
- [ ] Add structured logs/metrics with identifier and payload redaction.
- [ ] Add explicit opt-in packet capture/export and retention controls.
- [ ] Update README/docs to reflect verified parity.
- [ ] Document Hachimi forwarding without replacing existing installation.
- [ ] Verify GPL-3.0-only and third-party attribution.
- [ ] Run Go tests, frontend typecheck/tests and Linux/Windows/macOS builds.
- [ ] Test Steam Proton + Hachimi and independent plugins without overwriting game files/credentials.
- [ ] Publish source-to-target parity report with verified items and explicit blockers.

## Acceptance criteria

- [ ] No unexplained omissions in source inventory.
- [ ] Every in-scope source feature has a Go/Wails equivalent and parity evidence, or a documented blocker.
- [ ] Protocol, endpoint resolution, DTO projection and dispatch match source fixtures.
- [ ] Correlation uses endpoint + RequestId where required, never FIFO.
- [ ] Plugins preserve behavior, settings, routes, WebSocket and UI contribution semantics.
- [ ] Reference data and calculations match source.
- [ ] VPN, Hachimi and independent plugin configurations remain intact.
- [ ] Cross-platform builds and integration tests pass.
- [ ] Documentation accurately reports verified coverage and blockers.

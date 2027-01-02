# TODO: Port UmamusumeResponseAnalyzer into UmaJPVPN

## Goal

Integrate the functionality of [UmamusumeResponseAnalyzer (URA)](https://github.com/umaai-project/UmamusumeResponseAnalyzer) directly into UmaJPVPN as a native Go backend + React UI feature. Do not ship URA as a separate .NET process or require users to run a second desktop application.

Target the existing UmaJPVPN architecture (Wails v3, Go services, React/TypeScript) and preserve the current VPN client behavior.

## Compatibility and safety constraints

- [ ] Review URA's current packet-forwarding contract and pin the supported contract/version.
- [ ] Keep compatibility with existing Hachimi installations and configuration.
- [ ] Do not run the URA Hachimi-Edge installer or overwrite game executables, DLLs, mods, or existing Hachimi configuration.
- [ ] Do not modify, replace, or expose credentials/configuration belonging to independent plugins such as SparkCollectPlugin.
- [ ] Treat packet contents and game-provided identifiers as untrusted input; bound request sizes, queues, and retained data.
- [ ] Keep analyzer startup/shutdown independent from VPN connect/disconnect lifecycle.
- [ ] Clearly distinguish listener reachable from valid game packets received in status and diagnostics.

## Phase 1 — Architecture and protocol

- [ ] Audit URA host, endpoint catalog, packet collector, database, plugin contracts, and feature implementations.
- [ ] Write an UmaJPVPN analyzer architecture/design note mapping URA concepts to Go packages and Wails services.
- [ ] Implement HTTP receiver endpoints `/notify/request`, `/notify/response`, and `/notify/ping`.
- [ ] Validate required Hachimi headers, including request ID format and associated game metadata.
- [ ] Pair request/response packets by `(endpoint, X-Hachimi-Request-Id)`; never use FIFO pairing.
- [ ] Decode documented MessagePack payload formats and request compression safely.
- [ ] Implement bounded in-memory ingestion queues, backpressure/drop metrics, and clear error responses.
- [ ] Add configurable bind address/port, defaulting to loopback and allowing LAN binding only when explicitly enabled.
- [ ] Add protocol-level tests for valid, malformed, missing, duplicate, out-of-order, and unmatched packets.

## Phase 2 — Go domain model and persistence

- [ ] Define typed Go models for game metadata, endpoints, requests, responses, and decoded payloads.
- [ ] Port or independently generate endpoint catalog and response DTO coverage needed by supported analyzers.
- [ ] Add a versioned database schema and migrations for captured data and analyzer results.
- [ ] Implement retention limits, cleanup, and user controls for clearing captured data.
- [ ] Ensure database writes do not block packet ingestion or the VPN service.
- [ ] Add migration, serialization, and persistence/restart tests.

## Phase 3 — Analyzer/plugin architecture

- [ ] Design a Go-native analyzer registry with explicit lifecycle, capability metadata, and typed input/output contracts.
- [ ] Implement endpoint dispatch and isolate analyzer failures so one analyzer cannot stop packet collection.
- [ ] Define configuration and versioning for analyzers.
- [ ] Document the supported extension model (built-in analyzers first; external plugin loading only if secure and portable).
- [ ] Add analyzer lifecycle, dispatch, and failure-isolation tests.

## Phase 4 — Feature parity

Implement and verify the user-facing URA feature set, with availability tied to supported game versions, servers, scenarios, and data/plugin coverage.

- [ ] Training/career: event choices and their effects.
- [ ] Training/career: scenario turn and progression information.
- [ ] Training/career: skill purchase/scoring plan at career completion, including hint and status discounts.
- [ ] Uma Musume records: Hall of Fame / completed career horse data.
- [ ] Breeding: friend/parent and pedigree information.
- [ ] Arena: opponent/team information.
- [ ] Audit URA's current plugin catalog and add remaining analyzers in scope.
- [ ] Create representative packet fixtures and regression tests for every supported feature.
- [ ] Document unsupported endpoints/features rather than silently presenting incomplete results.

## Phase 5 — React UI and Wails integration

- [ ] Add an Analyzer section/page without disrupting VPN controls.
- [ ] Add live receiver state: listening, packet count, last packet, decode errors, queue drops, and per-endpoint activity.
- [ ] Add views for training events, scenario turns, skill plans, Hall of Fame, pedigrees, and Arena opponents.
- [ ] Add search, filtering, sorting, and detail views appropriate to each dataset.
- [ ] Add settings for receiver bind address/port, retention, and data management.
- [ ] Add clear empty, loading, unsupported-version, and error states.
- [ ] Expose typed Wails bindings/events; keep packet processing and persistence out of the frontend.
- [ ] Add frontend tests for core analyzer views and event updates.

## Phase 6 — Diagnostics, documentation, and release

- [ ] Add structured logs with endpoint/request ID context while redacting account identifiers and sensitive payload fields.
- [ ] Add an export/diagnostics flow that requires user action and warns about personal data.
- [ ] Update README with setup, supported Hachimi forwarding configuration, features, limitations, and troubleshooting.
- [ ] Document that `/notify/ping` confirms listener reachability only, not successful game data capture.
- [ ] Add protocol and architecture documentation, including compatibility notes.
- [ ] Verify GPL-3.0-only notices and preserve third-party license attributions for reused URA code/assets.
- [ ] Run Go tests, frontend typecheck/tests, and Linux/Windows builds.
- [ ] Test against Steam Proton + Hachimi without replacing game files or existing plugins.

## Acceptance criteria

- UmaJPVPN receives and pairs Hachimi request/response packets correctly using request IDs.
- Packet capture and analysis run in-process through Go; no .NET URA host is required.
- Existing VPN functionality and existing Hachimi/plugin configuration remain intact.
- Every feature marked supported has fixture-backed regression coverage and a working React view.
- Diagnostics distinguish packets received, decoded, paired, and analyzed.
- Documentation accurately states supported game versions, scenarios, endpoints, and known gaps.

## Implementation notes

This is a multi-phase port, not a one-commit feature. Land it incrementally behind an Analyzer feature boundary so the VPN client remains usable throughout development. Prefer reusable Go domain models and generated protocol data where appropriate; avoid blindly translating the entire generated C# DTO tree if only a subset is needed by implemented analyzers.

# Dockyard — Glossary

Authoritative definitions for Dockyard-specific vocabulary. Add a term here in the
same PR that introduces it. When in doubt, the RFC wins (AGENTS.md §15).

---

## A

**Agent Skill** — a directory under `skills/` containing a `SKILL.md` file
(per the agentskills.io specification) that teaches an AI coding agent one
coherent Dockyard workflow. Dockyard ships eight V1 skills (Phase 29):
`scaffold-a-server`, `add-a-tool`, `attach-a-ui-resource`,
`define-contracts`, `run-the-dev-loop`, `validate`, `package`,
`test-with-the-inspector`. AGENTS.md §19; D-141.

**`analytics-widgets`** — the V1 product-pattern template (Phase 24, RFC §10):
one MCP App that exposes three contract-first widget tools
(`create_chart`, `create_table`, `create_metric_card`) and renders each
inline through a Svelte App that composes the shared `web/ui` inventory
(plus the new `Sparkline`). Replaces the master plan's original name
`analytical-card`. D-124.

**`approval-flows`** — the V1 product-pattern template (Phase 25, RFC §10 + §8.6):
the Tasks × Apps showcase. Two contract-first task-augmented tools —
`request_approval` (generic approve/reject card) and `propose_with_edits`
(structured form with user-editable proposed values) — wired to one inline App
that drives the `input_required` round-trip from inside the iframe and
completes the task with the user's decision. Replaces the master plan's
original name `approval-flow` (singular).

**App runtime** — the Dockyard runtime library (`runtime/`): the importable Go
package tree — `runtime/server` (the MCP server core), and later
`runtime/apps`, `runtime/tasks`, `runtime/obs`, `runtime/store` — vendored into
every generated Dockyard app. A generated app's `main.go` stays thin and
delegates the protocol weight to the app runtime. RFC §3. D-020.

## B

**Benchmark** — a Go `BenchmarkXxx` function (standard `go test` toolchain)
measuring the cost of a hot reusable artifact — the obs ring buffer, a
`protocolcodec` codec, a `Store` driver operation. Benchmarks are a performance
baseline and a regression-spotting tool, run on demand via `make bench`; they
are deliberately not a CI gate. RFC §9.4. Phase 21.5. D-092.

**Build blocker** — a `dockyard validate` diagnostic class severe enough to fail
the build: an invalid manifest or schema, a missing or mismatched `ui://`
resource, an invalid MIME, an Apps/Tasks construct that violates the vendored
spec, stale generated contracts, or a missing required UI state. A `validate`
run carrying any build blocker exits non-zero. The complement is a *warning* —
reported but non-fatal. RFC §9.4. D-082.

**Boot check** — `dockyard install`'s post-write verification: a throwaway,
localhost, dev-only spawn of the freshly built server binary that drives one
real MCP `initialize` handshake to confirm the host config it just wrote
launches a working server. It is the test-only client carve-out (P4), never a
production or long-lived MCP client. Implemented in `internal/installpkg`.
RFC §14. D-088.

**Build pipeline** — the ordered sequence `dockyard build` runs to produce a
project's shippable artifact: regenerate the contract artifacts → run the
`dockyard validate` quality gate (a build blocker fails the build — P1 at build
time) → `vite build` the project's `web/` UI when one exists → `go build` one
CGo-free, statically-linked binary per cross-compile target with the UI
embedded → emit a SHA-256 checksum per artifact. Implemented in
`internal/buildpkg`. RFC §14. D-087.

**Bridge shell library** — the Svelte/TypeScript library (`web/bridge/`) vendored
into every Dockyard app. It implements the *View half* of the `ui/` `postMessage`
JSON-RPC dialect — the side that runs inside the App's sandboxed iframe — so app
authors never hand-write protocol code: it runs the `ui/initialize` handshake,
exposes `hostContext` as Svelte stores, fans out host→view notifications, offers
typed view→host helpers, negotiates display modes, and framework-manages
`viewUUID` view-state. Its peer, the *host half* of the same dialect, is the
inspector. Its wire layer (methods, notification shapes, capability + host-context
types, handshake lifecycle) is **pinned to and conformance-tested against the
vendored ext-apps schema** — a drift is a failing build, not a blank App — while
the runtime stays Zod-free (the schema is referenced only by the test layer;
D-182). RFC §7.2, §7.3. D-016, D-059, D-060, D-061, D-182.

## C

**CHANGELOG** — the top-level `CHANGELOG.md` (Keep a Changelog format,
Phase 30) recording every Dockyard release. Each version's
`## [<version>] - <YYYY-MM-DD>` section is the body of the matching
GitHub Release the `release` workflow creates. The v1.0.0 entry frames
the V1 story around the four binding properties (P1–P4). The heading
shape is load-bearing — `internal/changelogx` parses it directly.
D-154, D-157.

**`changelogx`** — `internal/changelogx`, the in-repo Keep-a-Changelog
parser + small CLI (`cmd/changelogx`) the release workflow consumes to
extract one version's section from `CHANGELOG.md` as the GitHub Release
body. Stdlib-only, pure-functional, golden-tested against the in-repo
`CHANGELOG.md` directly. Returns `ErrSectionNotFound` (exit 2 in the
CLI) for a missing version. Phase 30. D-157.

**Changelog supplement** — the auto-generated, Conventional-Commits-derived
list of what landed that the `release` workflow appends below the
hand-authored `CHANGELOG.md` section in a GitHub Release body. Rendered by
a pure, golden-tested `internal/changelogx.Supplement` (feat → Added, fix →
Fixed, the rest → Changed; `docs`/`chore`/`test`/`ci`/`build`/`style`
dropped); appended on a tag push only. The hand-authored prose stays the
canonical narrative (D-154); the supplement is the "what landed in detail"
companion. D-167.

**Capability negotiation** — the MCP exchange through which a host advertises
extensions and capabilities it supports: `initialize` for legacy `2025-11-25`
peers and request metadata plus `server/discover` for `2026-07-28`. Dockyard
reads it at run time and adapts; it never hardcodes a per-host capability matrix.
RFC §7.5, §19.1. D-011, D-190.

**Coordination identity** — the stable comparable process-local key used to
route a task's cancellation, input, result waiters, and worker cleanup to the
engine that owns it. Comparable `TaskStore` values identify themselves;
noncomparable stores and facades over a shared backend expose the key through
`tasks.CoordinationIdentityProvider`. D-192, D-196.

**Explicit legacy fallback** — a client first sends a complete modern
`2026-07-28` `server/discover` request, then starts a distinct `2025-11-25`
`initialize` lifecycle only after a recognized compatibility response. A
transport, authorization, malformed-response, or unrelated server failure does
not trigger downgrade. D-194.

**Cache policy** — typed server guidance attached to a list or resource response:
how long a client may reuse it and whether it may share it across principals. The
server derives it from its resource semantics; raw wire fields remain versioned
codec details. `server.CachePolicy` requires a non-negative, whole-millisecond
TTL. `Options.ResourceListCache` applies to resource and template lists;
`ResourceContent.Cache` applies to reads. Legacy responses omit this metadata.
RFC §19.1. D-193.

**Cache scope** — the sharing boundary of a cache policy, such as requestor-only
or safely shared. An authorization-aware response must not be marked shareable
unless its contents are independent of the verified principal. A resource read
defaults to private and immediately stale; public sharing must be explicit.
RFC §19.1. D-193.

**`ChartFrame`** — the template-local Svelte wrapper around Apache ECharts in
`templates/analytics-widgets/web/src/widgets/`. Owns ECharts setup, responsive
resizing, theme propagation via `hostContext.styles.variables`, and
cleanup-on-unmount. Lives in the template, not `web/ui/`, because wrappers
around third-party fat libraries do not belong in the shared inventory
(CLAUDE.md §20). D-127.

**Capability-set emulation** — the inspector's Host control: a set of capability
toggles (Apps on/off, Tasks on/off, which display modes the host grants) the
developer flips to render an App as a host that does or does not negotiate a
capability, exercising graceful degradation. Driven through the injectable
`hostContext`; it is a capability toggle set, never a hardcoded per-host
capability matrix (CLAUDE.md §6 / §13). RFC §7.5, §12. D-100.

**Capability-degradation test** — a `dockyard test` category (Phase 21) that
exercises a project across host capability sets — Apps negotiated or not, a
display mode supported or not — and asserts the project degrades gracefully:
never a crash, never a hardcoded host matrix. It resolves every App through the
registered `runtime/apps` host profiles and checks every UI-bearing tool has a
model-facing fallback. RFC §7.5, §12. D-089.

**Component inventory** — the shared set of Svelte components in `web/ui/` that
every Dockyard frontend surface composes rather than re-implementing. Phase 10a
delivers the V1 inventory; a genuinely new shared component lands in `web/ui/`
and `docs/design/CONVENTIONS.md` §3 in the same PR. AGENTS.md §20. D-066.

**Conformance suite** — the shared `runtime/store/storetest` test battery every
`Store` driver must pass. A new persistence guarantee is added to the suite once and
proven against every driver, never bolted onto one driver. RFC §13. D-025, D-026.
Dockyard also ships an **MCP spec-compliance conformance suite** under
`test/conformance/` (Phase 27) that round-trips every Apps + Tasks wire shape
through `internal/protocolcodec` against fixtures derived from the vendored spec
snapshots — the suite is the framework-side proof that Dockyard's wire shapes
conform to the spec. RFC §16. D-143.

**Codec** — a `protocolcodec` encoder/decoder pair for one negotiated MCP
`protocolVersion`. A codec encodes Dockyard domain types into MCP extension wire
formats and decodes wire formats back; it is obtained with `CodecFor` /
`CodecForStrict`. Encoders emit only current spec shapes; decoders tolerate
unknown keys and deprecated forms. RFC §5.4, §16. D-022.

**Contract struct** — a Go input or output struct that is the single source of
truth for a tool's schema. `internal/codegen` generates the tool's JSON Schema
from it (Phase 04) and `tygo` generates the TypeScript types from it (Phase 05);
a contract struct's top-level type must be an object (a struct or string-keyed
map). RFC §6.1. D-029, D-030.

**Contract-first** — the property (P1) that a tool's input and output are typed Go
structs (the single source of truth) from which JSON Schema, TypeScript types, and
fixtures are generated. RFC §6. D-004.

**Content split** — the routing rule for a tool result (RFC §6.3): the handler's
model-facing `Text` goes to `CallToolResult.content[]` (it enters the LLM
context) and its typed `Structured` output goes to `structuredContent` (UI-facing,
excluded from model context). The Dockyard handler runtime hardens the split so no
empty `TextContent` block is emitted when `Text` is empty. RFC §6.3. D-043.

**Contract reference** — the `"<package/path>.TypeName"` string a manifest's
`tools[].input` / `tools[].output` field holds: a reference to a Go contract
struct, not inline schema. Resolved to a JSON Schema through the manifest's
`ContractResolver` seam (the codegen pipeline). RFC §4.2, §6.1. D-037.

**Coverage band** — one of the three AGENTS.md §11 coverage tiers a Go package
is held to: 80% for a new package, 85% for the `Store` drivers and the
conformance-tested subsystems, 70% for CLI / tooling. Phase 21.5 makes the bands
a mechanical gate (see *coverage gate*). AGENTS.md §11. D-092.

**Coverage gate** — the mechanical per-package coverage check
(`internal/coveragecheck`) that parses a Go coverage profile, compares each
package to its coverage band, and fails the build on a shortfall — or on a
measured package with no configured threshold. Wired into `make coverage` and
CI; the frontend half is the Vitest `coverage.thresholds` enforced by
`make web`. RFC §9.4. Phase 21.5. D-092, D-093.

**Cross-compile matrix** — the set of GOOS/GOARCH target triples `dockyard
build` produces an artifact and a SHA-256 checksum for: darwin, linux and
windows × amd64 and arm64. Built sequentially, one `go build` per target with
`CGO_ENABLED=0` pinned; a per-target failure is collected and reported rather
than aborting the run. `buildpkg.DefaultMatrix()` returns it. RFC §14. D-087.

## D

**Dockyard Apps extension** — a `ui/` notification the bridge shell library
emits that is **not** in the MCP Apps schema — `ui/notifications/task-progress`
and `ui/notifications/elicitation-response`, serving the Tasks×Apps surface
(RFC §8, D-134). It functions only against a Dockyard-aware host (the inspector,
or Harbor as the MCP client); a stock host (e.g. Claude Desktop) ignores it.
Fenced in `web/bridge/src/dockyard-ext.ts`, separate from the conformed wire
surface, and asserted by the wire conformance test to be the only non-spec
message the bridge emits. D-183.

**docs site** — Dockyard's published technical-documentation site (Phase 29),
built with VitePress from sources under `docs/site/` and deployed to GitHub
Pages by `.github/workflows/docs.yml`. The site stitches together the home
page, getting-started walkthroughs per shipped template, per-surface guides,
an auto-derived CLI reference (`internal/clidocs`, D-140), the agent-skills
index, and reference pages that **transclude** the canonical RFC, master
plan, decisions log, glossary, and design conventions via VitePress's
`<!--@include: …-->` directive so the site cannot drift from the in-repo
canonical sources. D-137, D-141.

**dev loop** — the `dockyard dev` orchestrated edit-feedback cycle (Phase 19):
an embedded `fsnotify` watcher choreographing a Go-server restart on a `.go`
change, an in-process codegen re-run on a contract change, and a supervised Vite
dev server (which owns Svelte HMR) — all as one process tree from one command.
Dockyard does not shell out to `air` or `wgo`. RFC §9.2. D-084, D-085, D-086.

**`dockyard dev`** — the CLI verb (Phase 19) that runs the dev loop. A thin
wrapper over the `internal/devloop` orchestrator: it watches the project,
restarts the Go MCP server, re-runs codegen, and supervises Vite, tearing the
whole tree down cleanly on Ctrl-C. RFC §9.2, §9.1. D-084.

**`dockyard generate`** — the contract-first codegen CLI verb (Phase 18). It
runs the Design A pipeline (RFC §6.2) over a project: it regenerates the
per-contract JSON Schema files and the TypeScript contract types from the typed
Go contract structs, which are the single source of truth (P1). `generate` is
idempotent — a rerun with no contract change is a byte-identical no-op. RFC §6,
§9.1. D-081.

**`dockyard test`** — the contract + compliance gate CLI verb (Phase 21). It
runs, as one command, every test category Dockyard's quality bar is built on —
the project's `go test`, the contract-first assertions, the fixture/golden
snapshots, MCP spec compliance against the vendored specs, and
capability-degradation tests — and exits non-zero on a regression in any gating
category. A thin wrapper over the reusable `internal/testgate` engine. RFC §9.4,
§9.1. D-089.

**`DOCKYARD_TRANSPORT`** — the environment variable a scaffolded Dockyard server
reads to select its transport: `stdio` (the default when unset — the local
single-user mode) or `http` (the streamable-HTTP service mode). It is the
contract `dockyard run --transport` sets on the server child so a chosen
transport is actually honoured. Phase 21. D-090.

**`dockyard validate`** — the quality-gate CLI verb (Phase 18). It runs the
RFC §9.4 checks — manifest, schemas, tool↔UI mappings, MIME, spec compliance, UI
states, stale-codegen drift — and exits non-zero on any *build blocker*. It
wraps the reusable `internal/validate` engine, the same gate `dockyard build`
and `dockyard test` consume. RFC §9.4, §9.1. D-082, D-083.

**Design token** — a named, single-source visual constant — colour, spacing,
typography, radius, or elevation — shipped by Phase 10a as a `--dy-*` CSS custom
property (`web/ui/src/tokens.css`) with a typed companion (`tokens.ts`). Tokens
are the single source of visual truth: no `web/ui` component or Dockyard page
carries an ad-hoc hex or magic spacing number. `docs/design/CONVENTIONS.md` §5.
D-065.

**Dedicated origin** — the stable, per-App sandboxed-iframe origin a host serves
an App's HTML from (`_meta.ui.domain`), needed by APIs that allowlist origins
(CORS, OAuth callbacks). It is **host-minted and developer-supplied verbatim**: a
developer copies the exact value the host documents for a verified remote
deployment (e.g. a `*.claudemcpcontent.com` or `*.oaiusercontent.com` origin), or
leaves `App.Domain` empty for the host's default per-conversation origin.
Dockyard emits it byte-for-byte and does **not** synthesise it. RFC §7.5. D-176
(supersedes the auto-derivation of D-062/D-063).

**Delegated token exchange** — obtaining a downstream token by presenting the
validated inbound bearer token as an [RFC 8693](https://www.rfc-editor.org/rfc/rfc8693)
`subject_token` to a *trusted authorization server*, which independently
re-verifies it and mints a new token for the downstream audience. Distinct from
**token passthrough** (relaying the inbound token to a downstream resource API,
which the MCP spec forbids): here the inbound token stays audience-bound to this
server and reaches only the exchange. Dockyard supports it via the opt-in
`authz.Config.ExposeRawToken`; the handler is the RFC 8693 client, not Dockyard.
RFC §19.2. D-201.

**Deny-by-default CSP** — the Content-Security-Policy a UI resource gets when it
declares no `_meta.ui.csp` domains: zero external origins, so a single-file HTML
bundle just works. `runtime/apps` encodes it by **omitting** the `_meta.ui` CSP
rather than emitting an empty allowlist — a host applies its deny-by-default
policy when no CSP is present. A host may further restrict it but never loosen
it. RFC §7.4. D-048.

**Deployment mode** — one of the three run-time modes a single Dockyard app binary
supports: local **stdio** subprocess, **HTTP** service, or **Portico-managed**.
Selected at run time, not baked in. RFC §14.

**Display mode** — one of the three MCP Apps viewing styles: **inline** (widget),
**fullscreen**, **pip**. Negotiated at run time via `ui/request-display-mode` and
`hostContext.displayMode`, handled by the bridge shell library. RFC §7.2.

**Display-mode negotiation** — the runtime protocol exchange by which a View
moves between inline, fullscreen, and pip: the View calls
`ui/request-display-mode`, the host grants or denies, and the result is reflected
in `hostContext.displayMode`. The bridge shell only offers a mode the host
advertised in `availableDisplayModes` — capability-driven, never a host matrix.
RFC §7.2, §7.5. D-059.

**Dockyard app** — an MCP server (tools + resources) optionally extended with one or
more `ui://` UI resources. A plain MCP server and an MCP App are the same artifact
at different levels of completeness. RFC §4.1.

**Domain label** — *retired as a concept (D-176).* `App.Domain` is no longer a
host-agnostic label fed to host-profile derivation; it is the **dedicated
origin** itself, a host-supplied value carried verbatim onto `_meta.ui.domain`.
See **Dedicated origin**. RFC §7.5. D-176 (supersedes D-062).

**Drift cross-check** — the `internal/codegen` library check that hard-fails when
the generated JSON Schema and the generated TypeScript for a contract desync (a
property present in one artifact and absent or differently-optional in the
other), or when generated output is stale versus its Go source. Because Design A
generates schema and TypeScript independently (RFC §6.2), the cross-check is what
makes a generator bug a loud build failure rather than silent server↔UI drift.
Phase 18's `dockyard validate` command calls it. RFC §6.2. D-034.

## E

**Elicitation-response** — the View → host `postMessage` notification
(`ui/notifications/elicitation-response`) the bridge ships in Phase 25
through which an App answers a task's `input_required` prompt (RFC §8.4,
§8.6). The inspector's host-half forwards the typed params to its
backend, which posts a raw `tasks/result` JSON-RPC frame to the
attached server — the suspended task resumes with the user's reply.
D-134.

**Edge validation** — argument validation at the catalog edge: the Dockyard
handler runtime validates a tool call's incoming arguments against the tool's
generated input JSON Schema *before* the typed handler runs, so a schema-violating
argument becomes a typed `tool.ArgumentError` (wrapping `ErrInvalidArguments`)
rather than a panic or a vague failure. RFC §5, §6.3. D-044.

**Embedded UI bundle** — the built Svelte `dist/` tree compiled into the Go
binary via `//go:embed all:dist`. One `embed.FS` backs both the `ui://` MCP
resource handler and (Phase 22) the inspector's HTTP preview — there is never a
second copy of the UI assets. Surfaced at runtime as an `apps.Bundle`. RFC §14.
D-057.

**Ephemeral generator** — the small Go `main` `dockyard generate` templates into
a temp directory inside a project, `go run`s, and deletes, to produce the
contracts' JSON Schema files. It exists because the schema engine reflects on
real Go types the `dockyard` binary cannot see — the project's contract structs
live in a different module — and `internal/codegen` is not importable from a
scaffolded project. The ephemeral generator imports only the project's own
contracts package and the public `runtime/tool` API, so it compiles inside the
project's module. RFC §6.2. D-081.

**Embedded-struct flattening** — the `internal/codegen` step that inlines an
embedded (anonymous) struct's fields into the embedding interface's generated
TypeScript, matching how the JSON Schema and Go's own `encoding/json` promote
those fields. Without it the TypeScript and the schema disagree. RFC §6.2.
D-051.

**Enum registration** — supplying a named contract type's constant set to the
schema generator (`WithEnum`, or `EnumsFromSource` parsed from contract source)
so the generated JSON Schema carries an `enum` array. Reflection cannot see a
Go `const` block, so the values must be registered. RFC §6.1. D-051.

## F

**`FieldDiff`** — the shared `web/ui` component (Phase 25) that pairs an
original (current) value with an editable proposed value. Renders the
five V1 field types (`string`, `number`, `boolean`, `enum`, `text`) and
falls back to plain text for an unknown type. Used by the
`approval-flows` template's `propose_with_edits` App, reusable in any
human-in-the-loop / review-and-commit UX.

**Fixture switcher** — the inspector's Fixtures DetailRail panel: a
`happy` / `empty` / `error` / `permission` / `slow` / `large` selector wired to
the attached server's generated tool contracts. Selecting a fixture builds
synthetic `structuredContent` from the tool's generated output contract
(P1 — contract-first, never hand-written) and feeds it to the previewed App's
`tools/call`, so an App's UI states are exercised without a backend.
RFC §12, §6. D-100.

**Fuzz target** — a Go `FuzzXxx` function (standard `go test` toolchain) that
exercises a parse or decode surface — a `protocolcodec` wire decoder, the
`dockyard.app.yaml` loader, the codegen Go-source parser, the JSON-RPC tool-
argument frame path — against arbitrary input, asserting an invariant (no panic;
round-trip stability; never a malformed value). The seed corpus runs as an
ordinary CI test; a longer `-fuzz` session is run on demand. Phase 21.5. D-094.

**Forward-only migration** — an append-only, ordered, idempotent schema or data step
applied through the `Store` seam's migration runner. Once a migration has merged it
is never edited; the runner rejects reordering, removal, or post-merge mutation.
RFC §13, AGENTS.md §9. D-027.

## G

**Generated schema** — the JSON Schema produced from a contract struct by
`internal/codegen` via `google/jsonschema-go`. It is never hand-written (P1); it
is marshalled deterministically and pinned by golden tests so any drift is a
visible diff. The typed tool builder registers the generated schema on the tool,
so the schema a host sees is provably the contract. RFC §6.1, §6.2. D-030, D-031.

**Generated TypeScript** — `internal/contracts/contracts.ts`: the TypeScript
contract types produced from the Go contract structs by `internal/codegen` via
`gzuidhof/tygo`. The UI-facing half of the Design A codegen pipeline; never
hand-authored (P1), deterministic, headered with the `Code generated … DO NOT
EDIT.` marker, and pinned by golden tests. It is generated at the same path for
backend-only projects; Apps import the canonical artifact when present. Manifest
tool contracts must live in `internal/contracts`, so this one artifact contains
the complete App-facing type surface. RFC §6.2. D-032, D-033, D-198.

## G (continued)

**`getServer` seam** — the per-request server-selection callback the streamable-HTTP
transport invokes once per incoming HTTP request to choose the server that handles
it (the go-sdk's `getServer func(*http.Request) *Server`). Dockyard exposes it as
`HTTPOptions.ServerForRequest`; it is the seam for per-session and multi-tenant HTTP
wiring. RFC §5.2. brief 03 §2.3.

## H

**hostContext** — the host-supplied context delivered to a View in the
`ui/initialize` result and patched by `ui/notifications/host-context-changed`:
theme, `styles.variables` (standardized host CSS custom properties), `displayMode`,
`availableDisplayModes`, `locale`, container dimensions, and more. The bridge
shell exposes it as reactive Svelte stores. RFC §7.3. brief 01 §2.4.

**host-half bridge** — the *host* side of the `ui/` postMessage dialect
(`web/inspector/src/host/host-bridge.ts`, Phase 22) — the counterpart to the
bridge shell library's View half. It answers a View's `ui/initialize` request
with `hostContext` + `hostCapabilities`, sends `ui/notifications/initialized`,
fans host→view notifications, and grants display modes the App advertised. It
imports the `ui/` protocol contract verbatim from `@dockyard/bridge` — the
dialect is never forked. The inspector is its one consumer. RFC §7.3, §12.
D-097.

**Handler runtime** — the `runtime/tool` layer that wraps a contract-first tool
handler in production: it validates incoming arguments at the catalog edge (edge
validation), runs the typed handler, hardens the content split (RFC §6.3), and
raises routing flags for oversized or misrouted payloads. Built once per tool by
`Builder.Register`; safe for concurrent tool calls. RFC §5, §6.3. D-043, D-044,
D-045.

**Handler panic recovery** — the toolchain-enforced guarantee that an app
author's tool or resource handler that panics on a live MCP request becomes a
typed error result, never a server-process crash. Every handler-invocation path
in `runtime/server` routes through `guardHandler`, which `recover()`s a panic
into a `*panicError` (wrapping the `ErrHandlerPanic` sentinel) and logs the
stack. The "never panic across the MCP boundary" rule made a guarantee, not a
docstring instruction. AGENTS.md §5, §13. D-053.

**Handler span** — the `obs/v1` `tool.call` `SpanContext` that `runtime/server`
threads onto a tool handler's `context.Context` (via `obs.WithSpan`) so an
Logbook event emitted from *inside* the handler — most notably a
handler-emitted `log` event through the MCP-logging bridge — derives a child
span of the enclosing `tool.call` rather than minting an unrelated trace.
RFC §11.2. D-079.

**Host profile** — a pluggable set of host-specific *derivation functions* — the
extensibility seam (AGENTS.md §4.4) for a future host-blessed origin transform.
A host profile is algorithms, not a capability matrix. Implemented as the
`apps.HostProfile` interface; drivers self-register with the host-profile
registry. As of D-176 the only built-in profile is the **generic** verbatim
passthrough — `_meta.ui.domain` is host-supplied verbatim (see **Dedicated
origin**) and the synthesising Claude profile is retired; the seam survives for a
host-documented transform that may land later. RFC §7.5. D-012, D-176 (supersedes
D-062/D-063).

**Host-profile registry** — the process-wide interface + factory + driver
registry of `HostProfile` derivation drivers in `runtime/apps`. Drivers
self-register via `init()`; `HostProfileFor` looks one up by host id and an
empty id resolves to the `generic` verbatim default. It is the seam through
which a new host is a new driver file, never a core edit. RFC §7.5. D-062.

**HTTP security options** — the explicit security posture of Dockyard's
streamable-HTTP transport: DNS-rebinding (localhost) protection,
Origin/Content-Type verification, and cross-origin (CSRF) protection. Represented
by `runtime/server.HTTPSecurity` and set deliberately by Dockyard — never inherited
from an SDK default, because the go-sdk has flipped these defaults between releases.
`DefaultHTTPSecurity()` returns the recommended all-on posture. RFC §5.2.
AGENTS.md §7. D-040, D-041.

## I

**IIFE iframe bundle** — the shape an App's Vite build must emit: an
immediately-invoked function expression (`format: 'iife'`) with the
`<script type="module">` attribute stripped (the generated config's
`stripModuleType` plugin). An MCP App renders in a **sandboxed iframe
without `allow-same-origin`**, where browsers refuse to execute module
scripts; the IIFE form is the one that runs there. Switching the App's Vite
config to an ES-module build silently breaks rendering with no build error.
RFC §7.3, §14.

**Inspector** — Dockyard's local, test-only debug surface; the lone client-shaped
component. It implements the host half of the `ui/` bridge to render Apps locally,
surfaces the Logbook stream, fixtures, latency analytics, drift verdicts, and
capability-set emulation. Dev-mode-gated, localhost-only, read-only. RFC §12.

**Inspector auto-attach** — `dockyard dev`'s default behaviour of starting the
inspector as a third supervised child alongside the supervised Go server and
Vite, so the local debug surface is reachable without a second terminal. Opt
out with `--no-inspector` (CI / headless dev). The inspector is hosted
**in-process** rather than as a `bin/dockyard inspect` subprocess (D-162);
the dev loop pins the supervised Go server to HTTP on a known address so the
inspector has a deterministic MCP base URL to attach to. RFC §9.2, §12.
D-161, D-162.

**Inspector backend** — the Go side of the inspector (`internal/inspector`,
Phase 22): a localhost HTTP server that serves the `web/inspector` frontend
bundle and brokers the read-only inspector API. It refuses any non-loopback
bind with the typed `ErrNonLoopbackBind` before its listener opens — the
mechanical enforcement of the inspector's localhost-only property (RFC §12, the
CVE-2025-49596 lesson). D-096.

**Inspector relay** — the `internal/inspector` component that, read-only,
relays the Logbook SSE stream and a bounded JSON-RPC log to the inspector UI.
It is a pure SSE *client* of `runtime/obs`'s SSE sink (P2 — it consumes the
public Logbook contract, never runtime internals) and fans the stream to many
inspector UI clients without blocking on a slow one. RFC §11, §12. D-096.

**Inspector verdict** — one row of the inspector's Verdicts DetailRail panel: a
contract-drift, schema-validation, or spec-compliance result surfaced as an
ok / warn / error `StatusChip`. Sourced from `internal/validate.Run` — the same
`dockyard validate` quality-gate engine — so the inspector never reimplements
the checks. RFC §12. D-099.

**Invoker** — the inspector backend seam that performs one
operator-initiated `tools/call` against the attached MCP server.
`inspector.ToolInvoker` is the typed function shape;
`inspector.ToolsFromServer` is the V1 implementation: a short-lived MCP
client session per request, no long-lived client. Reached over the
inspector's `POST /api/tools/invoke` endpoint, gated by the existing
loopback bind. RFC §12. D-131.

**Install host profile** — the small per-MCP-host (`claude`, `cursor`)
structure in `internal/installpkg` that derives that host's MCP config-file
location — Claude Desktop's per-OS `claude_desktop_config.json`, Cursor's
`~/.cursor/mcp.json`. A filesystem-path derivation, not a capability matrix
(distinct from the `apps.HostProfile` iframe-origin derivation): `dockyard
install` writes a host config, and isolating the path here keeps a host's
location change one localized edit. RFC §14. D-088.

## K

**KV namespace** — a logical partition of a `Store`'s key space. Every key is
addressed by `(namespace, key)`; future sub-stores (`TaskStore`, `ObsStore`) each own
one or more namespaces, and the migration runner reserves `__store_migrations__`.
RFC §13. D-025.

## L

**logging bridge** — `server.LogBridge`, the Phase 16 MCP `logging` → `obs/v1`
`log`-event source. `LogBridge.Log` delivers a server log record as a standard
MCP `notifications/message` (a Dockyard server still speaks standard MCP
`logging` to any client) AND emits the same record as an `obs/v1` `log` event.
The bridge is an event source, never a back channel (P2); it resolves the
in-flight MCP `ServerSession` from the handler context so a typed tool handler
never touches a raw SDK session (P3). RFC §11.3. D-077.

## M

**Multi Round-Trip Request (MRTR)** — the MCP `2026-07-28` interaction pattern
where `tools/call`, `prompts/get`, or `resources/read` returns input requests and
optional opaque request state, and the client retries that original method with
a new JSON-RPC ID and the collected responses. Core MRTR is not task mid-flight
input: it does not call `tasks/update`, and its request state is never stored on
a task. RFC §19.1. D-192.

**Manifest** — `dockyard.app.yaml`, an app's control plane: it declares tools,
`ui://` apps, transports, and quality requirements, and drives `validate`,
`generate`, `dev`, `test`, `build`, and `install`. Loaded and structurally
validated by `internal/manifest` into a typed `Manifest` Go struct; invalid
manifests fail with source-located (`file:line`) errors. RFC §4.2. D-035, D-036.

**MCP semconv** — the OpenTelemetry semantic conventions for the Model Context
Protocol (the `mcp.*` and `gen_ai.*` attribute families, the `span.mcp.server`
span shape). Dockyard's Phase 16 `OTelEmitter` emits them as the OTel *export
vocabulary* — `mcp.method.name`, `gen_ai.tool.name`,
`gen_ai.operation.name=execute_tool`, `mcp.session.id`, `mcp.resource.uri`,
`network.transport`, `error.type`. The conventions are still "Development"
upstream, so they are contained in `runtime/obs/otel`; Logbook stays the
stable contract. RFC §11.3. brief 05 §3.4. D-076.

**`MigrationSet`** — an explicit, caller-owned, ordered collection of Store
migrations (`store.MigrationSet`). It replaced the former mutable process-global
migration registry: a caller builds a set (`NewMigrationSet`, `Add`, `MustAdd`,
`Extend`), passes it to `Store.Migrate(ctx, set)`, and two stores migrate
concurrently from independent sets with no shared state and no locking. A
sub-store exposes its migrations as a fresh set per call (e.g.
`tasks.Migrations()`). RFC §13. CLAUDE.md §9. D-073.

**MCP server core** — the `runtime/server` package: the part of the app runtime
that wraps the official Go MCP SDK and exposes Dockyard's server construction,
typed tool registration, and transport serve loop. The settled foundation
(RFC §5.1, D-002); Dockyard layers Apps, Tasks, and Logbook on top and never
forks the SDK. RFC §5. D-019, D-020.

**MCP App** — at the protocol level, an MCP tool carrying `_meta.ui` metadata that
links it to a `ui://` resource the host renders as a sandboxed iframe. Not a new
wire primitive — a convention over tools + resources. RFC §7.1.

**MCP Apps extension** — the MCP extension Dockyard implements server-side,
identified `io.modelcontextprotocol/ui` (SEP-1865, spec revision 2026-01-26).
It defines the `ui://` resource convention, the `_meta.ui` tool/resource
metadata, and the `postMessage` bridge dialect. Negotiated through the core
`extensions` capability; a host that does not advertise it still gets a fully
working plain MCP server. RFC §7. D-047.

**`_meta.ui`** — the nested MCP Apps metadata object. On a **tool** definition it
carries `{resourceUri, visibility}` linking the tool to its `ui://` resource, or
`{visibility}` alone for a view-less tool (D-207); on
a **`resources/read` response** it carries `{csp, permissions, domain,
prefersBorder}`. Dockyard emits only this nested form, never the deprecated flat
`_meta["ui/resourceUri"]` form; all encoding goes through `internal/protocolcodec`.
RFC §7.1. D-047, D-048.

## N

**No-template path** — `dockyard new <name>` invoked with no `--template`
flag: the first-class scaffold that produces a blank but working MCP server —
a manifest, one example contract-first tool, generated contract artifacts, a
runnable main, and a contract test. RFC §10 names it the first-class path;
templates are optional product-pattern showcases layered on later. RFC §9.1,
§10.

## O

**Operator-initiated `tools/call`** — a `tools/call` the inspector
issues against the attached MCP server in response to a UI action
(an operator filling the Tools panel's form and pressing Invoke). It
is the only mutating RPC the inspector emits; an agent or
off-localhost actor cannot trigger it (the endpoint is gated by the
same loopback bind as the rest of the inspector). Symmetric to the
inspector's read-only `resources/read` for App rendering (D-103);
both stay within P4 because the inspector remains the lone
client-shaped component, dev-mode-gated and localhost-bound. RFC §12.
D-131.

**Operator-initiated only** — the precise framing of the inspector's
mutating-call boundary, replacing the older "read-only" wording. Every
client-shaped operation the inspector performs has (a) a named
operator UI trigger, (b) a short-lived per-request MCP client session,
(c) a documented decision (D-099 / D-103 / D-131 / D-134) explaining
why it stays within P4. The framing is mechanically guarded by
`test/integration/phase27_inspector_security_test.go`'s
`mcp.NewClient` audit. RFC §12. D-144.

**Logbook** — the public-facing brand for Dockyard's observability protocol.
A canonical, versioned event stream every Dockyard server emits; the inspector
reads it directly, the optional OpenTelemetry adapter is another consumer,
and any third-party tool can subscribe. The wire format identifier is
`obs/v1` — a media-type-style version string used in code, packages, and on
the wire (e.g. `runtime/obs`, `obs.Event`); the user-facing name in the
README, docs site, and CHANGELOG is *Logbook*. The wire shape of `obs.Event`
is pinned by golden tests — a change is a versioned, documented
`schema_version` bump. RFC §11. D-008, D-074.

**`obs/v1`** — the wire format identifier for Logbook (the previous entry).
Kept as a separate glossary entry so a contributor searching for the wire
string lands on the same definition.

**`obs.Event`** — the one canonical Logbook event type (`runtime/obs`): a
`schema_version`, an event id, a timestamp, server/session identity, W3C
trace/span IDs, a `kind`, a `phase`, a typed per-kind `payload`, an optional
`duration_ms`, and an optional `ErrorInfo`. The only type the inspector and the
post-V1 console consume; no raw runtime or SDK type leaks through it. RFC §11.2.
D-074.

**Event kind** — the classification of an `obs.Event`: `tool.call`,
`resource.read`, `prompt.get`, `app.load`, `app.bridge`, `app.user_action`,
`host.compat`, `log`, `server.lifecycle`, `task.progress`. The set is closed for
obs/v1; a new kind is a versioned addition. RFC §11.2. D-074.

**Emitter seam** — the Logbook interface + factory + driver seam (`obs.Emitter`,
`obs.RegisterDriver`, `obs.Open`). The runtime depends only on `obs.Emitter`;
drivers register a factory in an `init()` block. Phase 15 ships the ring-buffer
driver; Phase 16's SSE sink and OTel adapter plug in behind the same seam.
CLAUDE.md §4.4. RFC §11.3. D-074.

**`FanOut`** — the bounded fan-out `obs.Emitter` (`runtime/obs`) that forwards
every `obs.Event` to several drivers at once — the ring buffer, the SSE sink,
and the `OTelEmitter` together. It is the CLAUDE.md §8 bounded fan-out: a slow
driver cannot stall a fast one because every driver's `Emit` is itself
non-blocking. A `FanOut` is a reusable concurrent artifact and `Close` joins its
drivers' close errors. CLAUDE.md §8. RFC §11.3.

**`OTelEmitter`** — Dockyard's optional, off-by-default OpenTelemetry export
adapter for `obs/v1` (`runtime/obs/otel`). It lowers an `obs.Event` onto an
OpenTelemetry span carrying MCP-semconv attributes (`mcp.*` / `gen_ai.*`); the
W3C Trace Context IDs `obs/v1` already assigns become the OTel span's
trace-id / span-id, so a Dockyard span nests under a calling Harbor agent's
`execute_tool` span. OTel is an interoperability *option*, never a prerequisite
to observe locally — the ring buffer and the SSE sink work with zero OTel
config. RFC §11.3. brief 05 §3.4. D-076.

**OTel export adapter** — the optional `obs/v1` driver (Phase 16) that maps an
`obs.Event` onto OpenTelemetry MCP semantic conventions for export to an
external observability stack. It is off by default and never a prerequisite to
observe locally — obs/v1 is the stable contract; the adapter absorbs OTel
semconv churn. RFC §11.3. D-074.

**Orchestrator** — the reusable, concurrency-safe `internal/devloop` package
(Phase 19) that implements the dev loop: it embeds the `fsnotify` watcher,
holds one supervisor per supervised child, runs codegen in-process on a contract
change, and tears the whole process tree down cleanly on context cancellation.
`devloop.Run` is its single public entrypoint; the `dockyard dev` verb is a thin
wrapper over it. RFC §9.2. D-084.

## P

**Protected Resource Metadata** — the RFC 9728 document through which an OAuth
protected resource advertises its canonical resource identifier, trusted
authorization server, supported scopes, and bearer-token presentation methods.
For a resource with a path, Dockyard serves the path-aware document under
`/.well-known/oauth-protected-resource/<resource-path>`. RFC §15, §19.2. D-195.

**`protocolcodec`** — the internal package (`internal/protocolcodec`) that is the
*only* place raw MCP extension wire formats are imported. Codecs are versioned and
keyed on the negotiated `protocolVersion`. The mechanism behind forward-
compatibility (P3). RFC §5.4. D-009.

**P1 / P2 / P3 / P4** — Dockyard's four binding properties: contract-first;
observability is a protocol; forward-compatibility by isolation; server-side only.
RFC §1.

**PageState** — the shared four-state async wrapper in the `web/ui` inventory.
It routes an async region to exactly one of loading / empty / error / ready; the
empty and error panels are mandatory and carry real copy plus a working
retry/action affordance. Every Dockyard page and async region routes through it.
`docs/design/CONVENTIONS.md` §4. AGENTS.md §20. D-066.

**Prompts panel** — the inspector rail tab (v1.1 Wave A) that lists the
attached server's registered MCP prompts and lets an operator invoke
`prompts/get` against one. Backed by two operator-initiated client-shaped
surfaces: `GET /api/prompts` (read-only `prompts/list`) and
`POST /api/prompts/get` (one short-lived MCP client session per click;
extends D-131's framing to a third read). The argument form is a flat
typed form keyed by `PromptArgument.Name` — contract-first does not extend
to prompts (D-152). RFC §12. D-163.

## Q

**Quality gate** — a `quality.*` knob in the manifest (`require_loading_state`,
`require_fixtures`, `require_contract_tests`, …) declaring a quality requirement
the app opts into. `internal/manifest` parses and shape-checks the `quality`
block; the gates are *enforced* by `dockyard validate`. RFC §4.2, §9.4. D-035.

## R

**Release pipeline** — the `.github/workflows/release.yml` GitHub Actions
workflow (Phase 30) that turns a `v*` tag push into a published GitHub
Release. Three jobs: preflight (`make preflight`), build (the RFC §14
cross-compile matrix via `internal/releasebuild` + per-artifact + aggregate
SHA-256 checksums), and release (CHANGELOG section extraction via
`internal/changelogx` + GitHub Release creation via
`softprops/action-gh-release`). Idempotent on re-run; also triggered by
`workflow_dispatch` for dry-runs (host-only matrix, no GitHub Release
created). D-155.

**`releasebuild`** — `internal/releasebuild`, the in-repo cross-compile
driver the release workflow consumes. Wraps `go build ./cmd/dockyard`
with `CGO_ENABLED=0` + `GOOS`/`GOARCH` set across the RFC §14 matrix,
names each artifact under the release-publish shape
(`dockyard-<version>-<os>-<arch>[.exe]`), writes per-artifact `.sha256`
sidecars + an aggregate `checksums.txt`. Separate from
`internal/buildpkg` (which is the per-Dockyard-project build pipeline).
Phase 30. D-156.

**Release dry-run** — the captured cross-compile-matrix + binary-help +
`make preflight` transcripts under `docs/release/v1.0.0/`, produced
locally by the maintainer before pushing the `v1.0.0` tag. Stand-in
proof the release pipeline works end to end before it can be exercised
against a real tag. The smoke script asserts the transcripts exist + are
non-empty; a future release-engineering pass replaces them with the
actual run's transcripts. Phase 30. D-160.

**Recorder** — the headless obs/v1 emit helper (`obs.Recorder`) a subsystem
uses to record events without hand-assembling an `obs.Event`. It binds a server
identity and an `obs.Emitter` once; each event it builds carries the schema
version, a fresh id, a timestamp, and the identity automatically. `runtime/server`,
`runtime/apps`, and `runtime/tasks` all emit through one shared Recorder. RFC §11.2.
D-074.

**Recursive contract** — a Go contract type that, directly or transitively,
contains itself. Dockyard extends its pinned schema inference engine for this
case, emitting deterministic package-qualified definitions under `$defs` and
local `$ref` back-edges. External references remain forbidden. RFC §6.1. D-193
(supersedes D-052).

**Request `_meta`** — the inbound `params._meta` of a `tools/call`, surfaced to a
typed tool handler read-only via `runtime/server.RequestMeta(ctx) map[string]any`
(threaded by both registration wrappers; the in-process `WithRequestMeta` is its
setter). It carries host-injected, per-call context — a user identity, a session
handle, an agent id — that a host attaches *outside* the model-filled
`arguments`. Dockyard surfaces the map verbatim and never populates, derives, or
inspects any key: the key set is the host's contract with the app, opaque to the
runtime. Exposed as the stdlib `map[string]any`, not the SDK's `mcpsdk.Meta`, so a
handler-facing API leaks no raw protocol type (P3); shallow-copied per call so a
handler mutating a top-level key cannot reach in-flight protocol state (nested
values stay shared — the seam is documented read-only; it may carry reserved keys
such as `progressToken`). The read-only sibling of **`RawArguments`**. RFC §5,
§6.3. D-189.

**Request-body limit** — the maximum byte size of an MCP streamable-HTTP request
body. `HTTPOptions.MaxRequestBodyBytes` sets it: zero preserves the SDK default
of 4 MiB, a positive value overrides it, and a negative value is a constructor
error (the go-sdk would treat negative as "no limit"; Dockyard refuses an
unbounded body on a transport exposed to untrusted clients). The same effective
bound is enforced by Dockyard's body-limit middleware before
authorization/decoding and forwarded to every SDK handler, so all lifecycles
reject an over-limit body with 413. RFC §5.2. D-204.

**Ring-buffer emitter** — the in-memory, bounded obs/v1 emitter driver
(`obs.RingBuffer`, registered as `"ringbuffer"`) Phase 15 ships — the source the
inspector pulls recent event history from. It is non-blocking by construction: a
full buffer overwrites its oldest event (counted via `Dropped()`), so a slow or
absent consumer can never stall the runtime. RFC §11.3. D-074.

**Resource template** — a server registration that serves a *family* of
resources addressed by an RFC 6570 URI template (e.g. `ui://app/{view}`) rather
than one fixed URI. Exposed as `runtime/server.Server.AddResourceTemplate` with
a typed `ResourceTemplateDef`; the handler receives the concrete URI a host
requested. The typed surface Phase 10's `ui://` auto-discovery composes. RFC
§5.1. D-054.

**Resource-not-found error** — the typed `server.ErrResourceNotFound` sentinel a
dynamic resource handler returns when a concrete URI does not exist. The server
maps it at the protocol edge to JSON-RPC `-32602` for `2026-07-28` and preserves
legacy `-32002` for `2025-11-25`; unrelated JSON-RPC errors are not rewritten.
RFC §5, §19.1. D-193.

**Routing flag** — a typed, non-fatal signal the handler runtime raises when a
tool's output is oversized (`FlagOversizeOutput` — serialized `structuredContent`
over the size budget) or misrouted (`FlagMisroutedContent` — UI-shaped JSON placed
in the model-facing `Text`). A flag never fails the tool call; it is recorded on
the tool's `Builder` and read through `Builder.Flags()`. RFC §6.3. D-045.

## S

**Server branding** — the optional logo, homepage, and description a Dockyard
server advertises in the MCP handshake's `serverInfo` (SEP-973):
`server.Info.Icons` (`[]server.Icon` — `Src` https/data, `MIMEType`, `Sizes`,
light/dark `Theme`), `WebsiteURL`, and `Description`. Emitted on both lifecycles
(via `mcp.Implementation` for legacy, `protocolcodec.EncodeServerInfo` for
modern); also declarable in `dockyard.app.yaml` (`icons`/`website_url`/
`description`). A host MAY render the icon and MAY ignore it — rendering is
client-dependent. RFC §5.1. D-203.

**Semver policy** — Dockyard's post-v1.0.0 versioning rule: major =
breaking (a public runtime API, the manifest schema, a CLI verb, the
`obs/v1` event shape, a P1–P4 binding property); minor = additive (a
new CLI verb, a new runtime API, a new manifest field with a sensible
default, a new template); patch = bug / docs / security fix. The
`obs/v1` `schema_version` bump rides with a Dockyard major. Documented
in `docs/RELEASING.md`. D-159.

**Scaffold** — the project tree `dockyard new` generates: the manifest, the
example contract-first tool, the generated contract artifacts, a runnable
`main.go`, a contract test, and project metadata. Owned by `internal/scaffold`;
deterministic for a fixed invocation and golden-pinned. RFC §9.1, §10.

**Scaffold post-step** — the `dockyard new` CLI-boundary phase that runs
`go mod tidy` + `dockyard generate` after the pure scaffold writes its tree,
so a fresh project is green under `dockyard validate` on the first try with
no manual command. Best-effort (a failure warns + points at the manual
fallback rather than failing the scaffold); opt out with `--no-postgen`. It
lives in `internal/cli`, not `internal/scaffold`, so the scaffold package
stays a network-free, golden-pinned file generator. Supersedes the D-139
manual workflow. D-166.

**§19 hygiene rule** — the AGENTS.md §19 rule that a PR changing user-facing
surface (a CLI verb, a manifest field, a template, the generated-project shape,
a public runtime API) **also updates the affected skill(s) and docs page(s) in
the same PR**. Mechanically enforced from Phase 29 onward by the
`internal/skillcheck` validator, the §19 hook in `scripts/drift-audit.sh`, and
the docs site build's dead-link check. D-138, D-142.

**`SKILL.md`** — the Markdown-with-YAML-frontmatter file at the root of an
Agent Skill, per the agentskills.io specification. Required frontmatter:
`name` (lowercase letters, digits and hyphens; ≤64 chars; matches the parent
directory name) and `description` (≤1024 chars). Validated by
`internal/skillcheck` in CI; a malformed `SKILL.md` fails drift-audit.

**`skillcheck`** — the in-repo SKILL.md validator (`internal/skillcheck`,
plus the small `cmd/skillcheck` CLI) Phase 29 introduces. Invoked by
`scripts/drift-audit.sh`'s §19 hook (D-138) and by `scripts/smoke/phase-29.sh`
to mechanically reject a malformed skill before it merges.

**Shape + size capture** — the default obs/v1 tool input/output capture policy
(`obs.CapturePolicyShape`): an event carries only the structural fingerprint of
a value (`obs.ValueShape` — kind, byte size, object field *names*, array length)
and never the values themselves, so secrets and PII never leak into the event
stream. Full-content capture (`CapturePolicyFull`) is an opt-in honoured only
when a redaction-aware `obs.Redactor` is supplied. CLAUDE.md §7. RFC §11.2. D-074.

**Structured presence** — the distinction between omitted `structuredContent`
and a present JSON `null`. A typed nil output is omitted by default;
`tool.Result[Out].StructuredPresent` (or the lower-level server equivalent)
forces it to be emitted as explicit null while retaining the typed output
contract. D-193.

**Single-file bundle** — the default build output for a Dockyard App UI: one HTML
file with no external origins, so the deny-by-default CSP works without declaring
domains. RFC §7.4.

**SSE sink** — `obs.SSESink`, Dockyard's out-of-band, localhost-bound
Server-Sent-Events `obs/v1` emitter driver (`runtime/obs`, driver name `sse`).
It streams the live `obs/v1` event stream to dev tooling — the Wave 8 inspector
consumes it — over its OWN loopback HTTP listener, so a stdio MCP server's
JSON-RPC pipe is never corrupted. It is non-blocking (a slow subscriber has
events dropped, never the runtime stalled) and refuses any non-loopback bind
address. RFC §11.3. brief 05 §3.3. D-075.

**`Store` seam** — the `Store` interface all durable state goes through (tasks,
`obs/v1` history, inspector state). V1 driver: `modernc.org/sqlite`. The seam keeps
a future Postgres driver addable without a rewrite. RFC §13. D-007, D-025.

**`Sparkline`** — the small, token-driven, pure-SVG inline chart added to
the shared `web/ui/` inventory in Phase 24. Reusable beyond
`analytics-widgets` (the inspector, the docs site, and any future template
may compose it). Documented in `docs/design/CONVENTIONS.md` §3. D-127.

**Store driver** — a concrete implementation of the `Store` seam registered via an
`init()` blank-import. V1 ships two: `inmem` (in-memory, for single-user stdio apps)
and `sqlite` (durable, `modernc.org/sqlite`). Every driver must pass the conformance
suite. RFC §13. D-026.

**Scaffold tasks-engine wiring** — the scaffold's emitted
`tasks.NewEngine` + `server.Options.Tasks` construction in a
materialised template's `main.go` whenever the template declares a tool
with `task_support` ∈ {`optional`, `required`} (Phase 25 / D-135). The
R2 follow-up D-108 named: a template that needs Tasks now ships a
self-contained, runnable scaffold; the developer does not hand-wire the
engine. Generalises beyond `approval-flows` to any future template (or
no-template scaffold) that needs the Tasks extension.

**Supervisor** — within the dev-loop orchestrator (Phase 19), a
`context`-scoped unit owning one child process's lifecycle: start, restart
(terminate-then-start, no orphan), and a clean stop with a SIGTERM-then-SIGKILL
grace window. The orchestrator holds one supervisor per supervised child — the
Go MCP server, the Vite dev server — and the inspector lands later as one more.
RFC §9.2. D-084, D-085.

**Streamable-HTTP transport** — the current MCP HTTP transport (the 2025-03-26
spec's streamable HTTP), one of Dockyard's two production transports alongside
stdio. `runtime/server.Server.HTTPHandler` returns an `http.Handler` serving it,
with explicit HTTP security options and the `getServer` per-request seam. RFC §5.2.
brief 03 §2.3.

**Stateless MCP lifecycle** — the MCP `2026-07-28` HTTP lifecycle in which every
request carries its own protocol version, client metadata, and capability context;
there is no `initialize` handshake or `Mcp-Session-Id`. It does not make an
application stateless: durable application data remains explicit in tool
arguments and the Store seam. RFC §19.1. D-190.

**Stale generated output** — a generated artifact (a JSON Schema or
`contracts.ts`) whose on-disk content no longer matches a fresh regeneration
from its Go contract source — i.e. the source changed without `dockyard
generate` being rerun. Detected by the drift cross-check (`codegen.CheckStale`);
a build blocker, never a warning. RFC §6.2. D-034.

## T

**Task** — a durable MCP Tasks state machine that wraps a task-augmented
request: instead of blocking for the final result, the receiver returns a task
the requestor polls and resumes. A task carries an ID, a lifecycle status, and
the underlying request's eventual result (RFC §8.1, brief 02 §2.1).

**Test gate** — the `dockyard test` command and its `internal/testgate` engine:
the contract + compliance gate that runs five test categories — `go test`, the
contract-first assertions, the fixture/golden snapshots, MCP spec compliance,
and capability-degradation tests — against a Dockyard project as one command,
exiting non-zero on a regression in any gating category. RFC §9.4. D-089.

**Task lifecycle** — the five-status state machine a task moves through:
`working` (mandatory initial), `input_required`, and the terminal `completed` /
`failed` / `cancelled`. Legal transitions are `working →
{input_required, completed, failed, cancelled}` and `input_required →
{working, completed, failed, cancelled}`; terminal statuses are immutable.
Enforced by `runtime/tasks.Engine` (RFC §8.3, brief 02 §2.2).

**`CreateTaskResult`** — the result a receiver returns for an accepted
task-augmented request, in place of the underlying request's own result. It
wraps the `Task` object; the actual result is fetched later via `tasks/result`
(RFC §8.3, brief 02 §2.3).

**`input_required`** — the non-terminal task status meaning the receiver needs
input from the requestor (e.g. an elicitation). The requestor responds by
calling `tasks/result`, the channel over which the elicitation is delivered
(RFC §8.3, brief 02 §2.5).

**Tasks engine** — `runtime/tasks.Engine`, the server-side `tasks/*` JSON-RPC
method router and task-lifecycle owner. It routes `tasks/get`/`result`/`cancel`/
`list` and substitutes a `CreateTaskResult` for a task-augmented `tools/call`.
The go-sdk cannot route a method outside its fixed dispatch table, so Dockyard
routes `tasks/*` itself behind the engine (RFC §8.2, brief 03).

**`TaskStore`** — the persistence seam for durable task state
(`runtime/tasks.TaskStore`). Phase 13 ships an in-memory driver; Phase 14
supplies the durable `Store`-backed driver — a typed facade over the `Store`
seam (`tasks.NewStore`, D-070) with its own forward-only migration, TTL
enforcement, per-requestor concurrency caps, and a purge sweep (RFC §8.5).
Proven against every backing by the shared `TaskStore` conformance suite
(`runtime/tasks/taskstoretest`).

**`TaskHandle`** — the handler-facing API for a long-running task
(`runtime/tasks.TaskHandle`, RFC §8.4): progress reporting, status messages,
cooperative cancellation, and `input_required`-driven elicitation. Handlers stay
sync-shaped — the `TaskHandle` is how a sync-shaped handler does long
async-feeling work. It exposes only clean Dockyard types; no raw experimental
protocol struct reaches it (P3).

**TTL purge sweep** — the background goroutine that reaps expired tasks from the
`TaskStore` on a manifest-tunable interval (RFC §8.5). It honours context
cancellation and shuts down cleanly — a reusable concurrent artifact.

**Auth-context binding** — the task-security rule (RFC §8.5, brief 02 §4.5) that
scopes `tasks/*` access to the requestor's authorization context: `tasks/get`/
`result`/`cancel` reject a task created under a different context (a typed
rejection indistinguishable from "not found", so the task's existence does not
leak), and `tasks/list` scopes to the caller and is withheld entirely when the
deployment cannot identify requestors.

**Tasks transport mount** — `runtime/tasks.Mount`, the seam that routes `tasks/*`
JSON-RPC frames into `Engine.Dispatch` ahead of the SDK server (the go-sdk
rejects unknown methods before middleware) and injects the `capabilities.tasks`
block into the `initialize` handshake. RFC §8.2's "shim, by necessity"; D-071.
A `runtime/server` server joins the mount onto its transports by attaching a
`tasks.Engine` via `server.Options.Tasks` / `Server.WithTasks` — `HTTPHandler`
wraps the SDK handler with `Mount.HTTPMiddleware` (inside the HTTP security
boundary) and `ServeStdio` runs the mount's stdio frame pump; D-108–D-110.

**Template-discovery seam** — `internal/scaffold.Registry` + the `Template`
interface (Phase 24): the extensibility seam that lets a future
`templates/<name>/` directory register itself with `dockyard new --template`
without modifying the CLI. Follows CLAUDE.md §4.4's interface + Registry +
`init()`-blank-import driver pattern; `LookupTemplate` returns
`ErrUnknownTemplate` on an unregistered name. D-128.

**Tool builder** — the `runtime/tool` fluent, typed API an app author uses to
declare an MCP tool: `tool.New[In, Out](name)` binds the input and output
contract structs, then `Describe`/`UI` (or `Visibility`)/`Handler` set the rest and `Register`
installs the tool on a server with its generated schema. The contract-first
app-facing surface (RFC §6, brief 04 §3). D-029.

**tool→App link** — the `_meta.ui.resourceUri` (and optional
`_meta.ui.visibility`) on a tool definition that tells a host which `ui://` App
resource renders the tool's result (RFC §7.1). The `runtime/tool` builder's
`.UI(appName)` resolves the App's name to its URI via the server's `AppLink`
seam and emits it at `Register`; an unregistered name is a loud error, never a
silently dropped link. RFC §7.1. D-173.

**Traceparent extractor** — the W3C TraceContext middleware on the streamable-
HTTP transport (`runtime/server.traceparentMiddleware`) that parses the
inbound `Traceparent` header and stamps the parsed parent `SpanContext` onto
the request context via `obs.WithInboundTrace`. Combined with
`obs.NewTraceFromContext` at the tool/resource handler edges, a Dockyard
handler's span inherits the calling agent's trace — a Dockyard span nests
natively under a Harbor agent's `execute_tool` span, satisfying the OTel
adapter's longstanding RFC §11.2 claim. Version `00` only; the W3C
`tracestate` vendor field is a versioned future addition. R5; D-122.

**Task support** — a tool's declared relationship to the MCP Tasks extension:
`forbidden`, `optional`, or `required` (manifest `task_support`, → `execution.taskSupport`
in `tools/list`). RFC §8.4.

**task-progress notification** — the `ui/notifications/task-progress` host→View
notification carrying a running task's `{ taskId, fraction?, message?, status? }`
so an App's card can render a live "62%". The View subscribes via the bridge's
`onTaskProgress`; the Dockyard runtime emits each `TaskHandle.Progress` /
`Status` call as an `obs/v1` `task.progress` `progress`-phase event and the
inspector forwards it. RFC §8.4. D-171.

## U

**Unauthenticated handshake** — the opt-in HTTP authorization posture
(`authz.Config.UnauthenticatedHandshake`, RFC §19.2, D-202) that serves the MCP
lifecycle and discovery methods without a token and requires a valid token only
on invocations. The exempt set is a Dockyard-owned, deny-by-default allowlist
(`initialize`, `notifications/initialized`, `ping`, `server/discover`, the
`*/list` discovery methods, and the transport-lifecycle GET/DELETE); every other
method fails closed to token-required. It unblocks a multi-user runtime that
opens one shared connection and runs the handshake with no per-user token —
discovery public, invocation protected (the Stowage / D-152 trade). Off by
default.

**UI auto-discovery** — the RFC §7.6 convention by which a `.svelte` file under
`web/src/apps/` becomes a `ui://` resource without a manual registration call:
`apps.Discover` walks the convention directory and lifts each file into a
`DiscoveredApp`, and `manifest.WriteDiscoveredApps` writes the resulting
`apps[]` entry back into `dockyard.app.yaml` so the tool↔UI wiring stays
visible and inspectable — convenience without hiding the architecture. The
`tools[].ui` link itself stays an explicit developer-authored field. RFC §7.6.
D-056.

**UI resource** — a resource served under the `ui://` scheme with MIME type
`text/html;profile=mcp-app`, containing the App's HTML bundle. RFC §7.1.

## V

**V2 backlog** — `docs/V2-BACKLOG.md`, the consolidated post-V1 deferral
list (Phase 30). Every recorded post-V1 deferral lives there with: a
short title, its originating decision number(s), the deferral rationale,
and the criteria a future phase or PR would need to meet to claim it
(the "definition of done"). A new deferral lands in V2-BACKLOG in the
same PR that records it in `docs/decisions.md`. D-158.

**Vendored ext-apps schema** — the machine-readable
`@modelcontextprotocol/ext-apps` schema mirrored into `web/bridge/src/spec/`,
pinned by upstream commit SHA + date, from which the bridge shell library's
`ui/` wire types are pinned (via the test layer) and against which its outbound
wire is conformance-tested. The View-side analogue of the `internal/protocolcodec` seam
(§5.4) and the vendored Tasks schema (§8.2) — a vendored spec in machine-
readable form. RFC §7.3, §10. D-182.

**Vendored spec** — an external MCP specification mirrored into
`docs/specifications/`, pinned by upstream commit SHA + date, so Dockyard's
build is reproducible and the source of truth is searchable in-repo. A spec bump
is a deliberate, reviewed update of the vendored file. RFC §16. AGENTS.md §10.

**Verified principal** — the immutable identity derived after an OAuth resource
server validates an inbound bearer token. It carries trusted issuer, subject,
audience/resource, and scopes into a request; token expiry is validated but is
not part of the principal. It is never a raw bearer token or an MCP session
identity. Dockyard derives Task and authenticated MRTR binding from its issuer,
subject, and resource. RFC §19.2. D-196.

**Versioned codec** — the forward-compatibility mechanism of `protocolcodec`:
codecs are keyed on the negotiated MCP `protocolVersion`, so a spec revision
registers a *new* codec for the *new* version while older peers keep theirs — a
spec bump is localized, never a refactor. RFC §16. D-009, D-022.

**View** — an MCP App's UI running inside the host's sandboxed iframe; the
client-shaped peer of an MCP host in the `ui/` `postMessage` dialect. The bridge
shell library implements the View side of that dialect. RFC §7.3. brief 01 §2.4.

**View-less tool** — a tool that declares who may call it
(`_meta.ui.visibility`: `model`, `app`, or both) but links no App view: its
tool definition carries no `_meta.ui.resourceUri`, so a host that renders MCP
Apps never embeds an App for its result, while a host still lets a same-server
App call it when the visibility includes `app`. Declared with the `runtime/tool`
builder's `.Visibility(...)`, which is mutually exclusive with `.UI(...)`; the
manifest entry omits `tools[].ui`. RFC §7.1. D-207.

**viewUUID** — the `_meta.viewUUID` key under which the bridge shell persists an
App's view-state across host-driven re-renders. The bridge framework-manages it:
asking for the same `viewUUID` again recovers the same state snapshot. RFC §7.3.
D-060.

## W

**W3C Trace Context** — the W3C distributed-tracing standard
(<https://www.w3.org/TR/trace-context/>) obs/v1 adopts for its correlation IDs:
a 16-byte trace-id and an 8-byte span-id, lowercase hex. Modelled in
`runtime/obs` as `obs.SpanContext` (`NewTrace`, `Child`). Adopting it means a
Dockyard server's spans nest natively under a calling Harbor agent's
`execute_tool` span, and Phase 16's OTel adapter has spec-shaped IDs to export.
RFC §11.2. D-074.

**Wire conformance test** — a `web/bridge` test that `.parse()`s the
bridge shell library's emitted `ui/` payloads (the `ui/initialize` params and
every View→host request/notification) against the vendored ext-apps schema. It
turns silent wire drift into a failing build — the structural guard that would
have caught the v1.6.1 handshake bugs (D-179/D-180/D-181). The inspector host is
held to the same schema. RFC §7.3. D-182.

**Stale-if-error (JWKS)** — bounded use of the last successfully fetched known
verification keys after cache expiry on issuer transport errors, timeouts, HTTP
5xx or 429; rejected documents and other HTTP statuses fail closed.
`jwtjwks.Config.MaxStale` limits the additional lifetime; zero disables fallback.
Refresh failures never move the deadline, unknown keys still require successful
refresh, and recovery replaces the set immediately. D-206.

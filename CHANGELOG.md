# Changelog

All notable changes to Dockyard are recorded in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and the project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
The post-v1.0.0 semver policy is documented in
[`docs/RELEASING.md`](docs/RELEASING.md).

A version's section is the canonical release-body source for the
GitHub Release the `release` workflow creates; the
`internal/changelogx` extractor reads from this file directly, so the
heading shape (`## [<version>] - <YYYY-MM-DD>`) is load-bearing.

Pre-v1.0.0 history is not reconstructed here. The repository was a
doc-driven build with thirty named phases (00..30); the phase-by-phase
record lives in `docs/plans/` and the architectural decisions log in
`docs/decisions.md`. The v1.0.0 entry below tells the developer-meets-V1
story instead — what shipped, how it hangs together, what is
deliberately deferred to V2.

## [Unreleased]

## [1.16.0] - 2026-12-15

### Added

- **View-less tool visibility — `.Visibility(...)` on the tool builders.**
  `tool.New[In, Out](name).Visibility(tool.VisibilityModel, tool.VisibilityApp)`
  (and the same method on `tool.NewContent`) declares who may call a tool
  without linking it to an App view: the tool definition carries
  `_meta.ui.visibility` only — no `_meta.ui.resourceUri`, and never the
  deprecated flat key. Use it for agent-facing tools that have nothing useful
  to show inline but that your App may also call. A host that renders MCP Apps
  embeds an App only for a tool that carries a `resourceUri`, so the agent's
  call stays a plain result, while a host still lets the App call any tool
  whose visibility includes `app`. Previously the only way to emit visibility
  was `.UI(app, visibility...)`, so every agent call to such a tool embedded the
  App inline.
  - `.Visibility` and `.UI` are mutually exclusive: calling both (in either
    order), calling `.Visibility()` with no values, or passing a value other
    than `model` / `app` is a loud `Register` error, and the tool is not
    installed. `.UI` behaviour is unchanged.
  - No App has to be registered for a view-less tool, and its
    `dockyard.app.yaml` entry omits `tools[].ui`.
  - `apps.ToolVisibilityMeta(...)` builds the same `_meta` for a tool
    registered directly through `server.ToolDef.Meta` ([D-207](docs/decisions.md)).

## [1.15.0] - 2026-11-09

### Fixed

- JWT/JWKS validation can retain known verification keys during issuer outages
  with bounded stale-if-error caching. Set `jwtjwks.Config.MaxStale` to
  `jwtjwks.DefaultMaxStale` for a 24-hour window (maximum 7 days); zero preserves
  rejection after cache expiry. Unknown keys still require a successful refresh,
  retries remain rate-limited from attempt completion, and recovery immediately
  replaces the key set. Only transport errors, timeouts, HTTP 5xx and 429 permit
  fallback; rejected key sets and other HTTP statuses fail closed. Stale callers
  use cached keys while one refresh is in flight. Retention starts at fetch start,
  and content-free Warn/Info logs mark stale mode and recovery.

## [1.14.0] - 2026-08-27

### Added

- **Standard typed tool content.** Complete-only contract-first handlers can
  return the official MCP `ImageContent`, `AudioContent`, `ResourceLink`, and
  `EmbeddedResource` blocks alongside model-facing text through the additive
  `runtime/tool.NewContent` path. The released `tool.Result` and
  `server.ToolOutput` APIs remain source-compatible, while invalid or
  sampling-only blocks are rejected before serialization ([D-205](docs/decisions.md)).

## [1.13.0] - 2026-08-12

### Added

- **Configurable streamable-HTTP request-body limit —
  `HTTPOptions.MaxRequestBodyBytes`.** The streamable-HTTP transport has always
  bounded MCP request bodies at the go-sdk's hard-coded 4 MiB default
  (`mcp.DefaultMaxRequestBodyBytes`), enforced by Dockyard's own middleware
  before authorization or protocol decoding — a sound DoS default, but not
  tunable. It now is, via a new public `server.HTTPOptions.MaxRequestBodyBytes
  int64`:
  - **Zero preserves the SDK default (4 MiB).** An unset option behaves exactly
    as before — same limit, same `exceeds 4 MiB` 413 message — so existing
    servers are byte-for-byte unaffected.
  - **A positive value overrides the bound and is enforced twice, in
    lock-step:** by Dockyard's body-limit middleware (still ahead of
    authorization and decoding, so an oversized body never triggers auth/JWKS
    work) and by the SDK handler — the value is forwarded into every lifecycle
    the shared handler builds, Legacy, the deprecated Stateless+Legacy,
    Stateless20260728, and both Dual legs — so the outer and SDK bounds can
    never disagree. A server that legitimately accepts large inputs can raise
    the limit; a stricter operational requirement can lower it.
  - **A negative value is a constructor error.** `HTTPHandler` returns an error
    instead of inheriting the SDK's "negative disables the limit" semantics on a
    transport exposed to untrusted clients — Dockyard never silently disables
    the DoS bound.
  - **An over-limit request is rejected with 413, content-free** — before the
    body is parsed as protocol content: a fixed-Content-Length POST on the
    declared size alone (the body is never read), a chunked POST as soon as the
    bound is crossed — in every lifecycle mode, with a limit-specific message.
  Off by default; the default 4 MiB behavior is unchanged ([D-204](docs/decisions.md)).

## [1.12.0] - 2026-07-23

### Added

- **Server branding — logos, homepage, and description in `serverInfo`
  (SEP-973).** `server.Info` gains optional `Icons []server.Icon`, `WebsiteURL`,
  and `Description`, emitted in the MCP handshake's `serverInfo` on both the
  legacy `2025-11-25` and stateless `2026-07-28` lifecycles, so a host can render
  your server's logo beside its name. `server.Icon` carries `Src` (an `https://`
  URL or a `data:` URI, required), `MIMEType`, `Sizes`, and a light/dark `Theme`;
  it is Dockyard's own type, never the raw SDK struct. The same branding can be
  declared in `dockyard.app.yaml` (`icons`, `website_url`, `description`) and is
  checked by `dockyard validate`. Icon rendering is client-dependent — a host MAY
  show the icon and MAY ignore it — so this makes a logo possible, not
  guaranteed. Off by default: an unbranded server's `serverInfo` is unchanged.
  See the server-branding guide.

## [1.11.0] - 2026-07-22

### Added

- **Opt-in unauthenticated MCP handshake — authorization required only on
  invocations.** A new `authz.Config.UnauthenticatedHandshake` (default `false`)
  serves the MCP lifecycle and discovery methods without a token, and requires a
  valid token only on invocations. This unblocks a multi-user runtime that opens
  one shared connection and runs `initialize` / `server/discover` / `tools/list`
  with no per-user token (the token is per-user and exists only at tool-call
  time); previously every handshake call 401'd against a Dockyard resource
  server, so the connection never established and no tools were discovered. The
  exempt set is a Dockyard-owned, deny-by-default allowlist — lifecycle
  (`initialize`, `notifications/initialized`, `ping`, `server/discover`) and
  discovery (`tools/list`, `resources/list`, `resources/templates/list`,
  `prompts/list`), plus the transport-lifecycle stream-open GET and teardown
  DELETE. Every other method — `tools/call`, `resources/read`,
  `resources/subscribe`, `resources/unsubscribe`, `prompts/get`,
  `completion/complete`, `logging/setLevel`, `tasks/*`, any other notification,
  and any unknown or future method — still requires a valid token, so an
  invocation can never be accidentally exposed; a batch is exempt only when every
  element is. A token presented on an exempt method is still validated for
  identity and its principal populated (so discovery can be identity-filtered),
  while required scopes gate invocations, not discovery. This is the
  discovery-public / invocation-protected trade: tool names, schemas, and
  descriptions become discoverable without a token — the intended trade-off, and
  the reason it is opt-in. Off by default; existing servers are unaffected. See
  the OAuth protected-resource guide.

## [1.10.0] - 2026-07-20

### Added

- **Opt-in access to the validated inbound token for RFC 8693 delegation.** A
  new `authz.Config.ExposeRawToken` (default `false`), with the
  `authz.WithRawToken` / `authz.RawTokenFromContext` accessor pair, lets a
  resource server that performs delegated token exchange retrieve the validated
  inbound bearer token from the handler context — for the sole purpose of
  presenting it as an RFC 8693 `subject_token` to a trusted token-exchange
  endpoint. The token is exposed only after full validation (signature, issuer,
  resource, subject, required scopes), is request-scoped, never enters durable
  Task or MRTR continuation state, and is never logged. This is delegation, not
  token passthrough: the inbound token stays audience-bound to the server, and
  the handler must present it only to the trusted exchange — never to a
  downstream resource API. Off by default; existing servers are unaffected. See
  the OAuth protected-resource guide.

## [1.9.2] - 2026-07-20

### Fixed

- **Confirmed and locked SEP-2575 `serverInfo` coverage for modern Tasks.**
  On the `2026-07-28` protocol, `tasks/get`, `tasks/update`, and `tasks/cancel`
  results now have regression tests asserting they carry the `serverInfo`
  `_meta` and `resultType` discriminator, matching every other modern result.
  The modern protocol is served only over stateless HTTP — it cannot be
  negotiated over stdio, whose sessions remain on the `2025-11-25` lifecycle —
  so no server-visible behavior changed; this release adds the tests and
  documentation that pin the invariant.

## [1.9.1] - 2026-07-17

### Changed

- **Upgraded the MCP Go SDK to `v1.7.0-pre.3`.** This prerelease continues
  aligning the `2026-07-28` protocol with the specification, including
  SEP-2575: on `2026-07-28` responses a server now identifies itself in each
  result's `_meta` (under `io.modelcontextprotocol/serverInfo`) rather than as
  a top-level `serverInfo` field. Dockyard emits the server's name, title, and
  version in that location on modern-protocol results served through the SDK
  response path; `2025-11-25` and earlier responses are unchanged. Clients
  reading `serverInfo` from the
  discovery result's top level on the `2026-07-28` protocol must read it from
  `_meta` instead.

## [1.9.0] - 2026-07-13

### Added

- **MCP `2026-07-28` support alongside the existing `2025-11-25`
  lifecycle.** One HTTP endpoint now dispatches explicitly by protocol version,
  supports stateless `server/discover`, carries request-scoped client metadata
  and capabilities, and preserves the legacy initialize/session flow without
  body sniffing or silent fallback.
- **Modern Tasks and multi-round-trip input.** Dockyard now advertises and serves
  `tasks/get`, `tasks/update`, and `tasks/cancel` through the modern extension,
  keeps legacy Tasks isolated behind its versioned codec, and supports both core
  request-state retries and durable mid-task input without conflating their
  lifecycles.
- **OAuth 2.1 protected-resource support for HTTP servers.** Applications can
  opt into RFC 9728 metadata, Bearer challenges, required scopes, JWT validation,
  trusted RFC 8414 discovery, bounded JWKS rotation, and verified-principal
  propagation into tools, Tasks, and authenticated continuations. Dockyard
  remains a resource server; OAuth client flows and credentials remain outside
  its scope.
- **JSON Schema 2020-12 contract generation.** Generated contracts now support
  bounded local `$defs`/`$ref` recursion, composition, arbitrary structured
  output values, explicit JSON `null`, typed cache metadata, and modern
  resource-not-found semantics.

### Changed

- **Generated contract ownership is explicit and safe.** `dockyard generate`
  records canonical artifact paths and hashes in
  `.dockyard/generated-artifacts.json`, removes only verified obsolete output,
  and uses root-confined staged writes, rollback, and symlink-safe cleanup.
  `validate` and `test` reject stale, edited, missing, or noncanonical artifacts.
- **Generated TypeScript is canonical at
  `internal/contracts/contracts.ts`.** Backend-only and UI-bearing projects now
  share one stable artifact layout. Template Apps import those generated types
  instead of maintaining handwritten structured-output copies.
- **Inspector, install checks, scaffolds, examples, and quality gates now use
  strict modern-first negotiation.** Legacy fallback occurs only for recognized
  compatibility responses; malformed, unauthorized, future-version, and
  unrelated failures never downgrade.

### Fixed

- Hardened concurrent Tasks admission, cancellation, expiration, result waiting,
  input delivery, per-requestor limits, and shared-store ownership across
  independently routed engines. Atomic-capable stores use their native
  operations; existing `TaskStore` implementations remain source-compatible
  through validated coordination fallbacks.
- Closed schema/TypeScript parity gaps for recursive and embedded fields, byte
  aliases, imported types, `encoding/json` tags, `json:",string"`, ignored
  fields, custom marshalers, and pointer scalar contracts. Unsupported
  addressability-dependent encoders now fail generation instead of producing a
  misleading wire contract.
- Modern successful responses now include the required
  `resultType: "complete"` discriminator while preserving task and
  `input_required` result variants and legacy response shapes.
- Bounded all MCP and inspector request bodies, added inspector Host, Origin,
  Content-Type, anti-framing, and strict JSON-RPC response checks, and made
  subprocess/session cleanup deterministic under failure and race-test load.
- Corrected JWT/JWKS refresh throttling, same-key-ID rotation, key metadata,
  algorithm/key bounds, scope grammar, principal invariants, and policy snapshot
  ownership.
- Added strict stateless transport leak regressions. Repeated full-handler and
  bare-SDK comparisons release every temporary server reader after request and
  server teardown; the previous leak allowance was removed.

## [1.8.0] - 2026-06-30

### Added

- **Tool handlers can now read the inbound request `_meta`.** A typed tool
  handler decoded only `arguments` and had no path to `params._meta` — the
  sibling field a host uses to attach per-call context (a user identity, a
  session handle, an agent id) *outside* the model-filled arguments. The runtime
  now threads `params._meta` onto the handler context in both registration
  wrappers, surfaced read-only via the new `runtime/server.RequestMeta(ctx)
  map[string]any` accessor (with `WithRequestMeta` as its in-process setter, for
  tests and the inspector). Dockyard is a pure consumer: it surfaces the host's
  map verbatim and never populates, derives, or inspects any key — the key set is
  the host's contract with the app. The accessor exposes the stdlib
  `map[string]any` (not the SDK's `_meta` type) so a handler-facing API leaks no
  raw protocol type, and the map is shallow-copied per call so a handler mutating
  a top-level key cannot reach in-flight protocol state (nested values stay
  shared — the seam is documented read-only). Mirrors the existing `RawArguments`
  seam. Additive and backwards-compatible ([D-189](docs/decisions.md)).

## [1.7.3] - 2026-06-02

### Fixed

- **Template scaffolds no longer pin `v0.0.0`.** `dockyard new --template
  analytics-widgets` / `--template approval-flows` previously hardcoded
  `require github.com/hurtener/dockyard v0.0.0` in the generated `go.mod`, so a
  project scaffolded with a published CLI failed `go mod tidy` with
  `unknown revision v0.0.0` unless `--dockyard-path` (and its `replace`
  directive) was supplied. The template `go.mod.tmpl` now resolves the Dockyard
  version through a `__DOCKYARD_VERSION__` token — the same release-version pin
  the blank scaffold already applied — so a `go install …@latest` CLI pins the
  real release version and resolves the published module flag-free
  ([D-186](docs/decisions.md)).
- **The distributed inspector now actually works.** Every distributed `dockyard`
  binary — both `go install …@latest` and the cross-compiled GitHub Release
  downloads — previously shipped a non-functional inspector: `dockyard dev` /
  `dockyard inspect` served a placeholder page (*"The inspector frontend has not
  been built yet"*) because the embedded Svelte SPA bundle was gitignored and
  neither distribution channel ran the local `make inspector-bundle` step. The
  bundle (`internal/inspector/dist/`) is now committed, so the embedded inspector
  is the real SPA on every channel; a CI freshness gate
  (`make inspector-bundle-check`) keeps the committed bundle in lock-step with
  `web/inspector` source ([D-187](docs/decisions.md)).

### Documentation

- **Template walkthroughs now spell out the web setup before the dev loop.** The
  getting-started and template-walkthrough pages make explicit that a template
  ships a Svelte UI requiring `(cd web && npm install)` and a one-time
  `dockyard build` before `dockyard dev` — without them the dev loop fails with
  `vite: command not found` and `open web/dist/index.html: file does not
  exist`. The pages also document that `dockyard dev` auto-attaches the inspector
  (and the standalone `dockyard inspect` alternative), and lead the scaffold
  commands with the flag-free published-CLI form.

## [1.7.2] - 2026-06-02

### Changed

- **Published-docs refresh.** The docs site (`docs/site/`) no longer reads as
  v1.0.0: install commands use `@latest`, the home "Released" callout is
  version-agnostic, and "V1" era phrasing is removed. The Svelte App sketches in
  the getting-started and UI-resources guides were rewritten to the real
  `dockyard-bridge` API (`createBridge()` → `bridge.onToolResult(r =>
  r.structuredContent)` → `bridge.connect()`) — the previous sketches showed a
  top-level API that no longer exists — and now compose `dockyard-ui`'s
  `PageState`. The inspector guide notes it validates the App handshake and sizes
  the preview; the approval-flows guide flags inline elicitation as
  Dockyard-host-only.

### Fixed

- **`dockyard new --help` no longer lists a non-existent `inspector` template**
  (only `analytics-widgets` and `approval-flows` ship). The auto-generated CLI
  reference is regenerated accordingly.

## [1.7.1] - 2026-06-02

### Fixed

- **The `approval-flows` template now passes `dockyard build`. (D-184)** A
  contract with a free-shape `map[string]any` field whose Go doc comment contains
  an example object literal (e.g. `{"subscribers": 1247}`) was wrongly reported as
  a schema↔TypeScript drift, blocking the build. The generated code was correct;
  the drift cross-check's line-oriented TypeScript parser mistook the example's
  closing `}` (on a JSDoc comment line) for the interface's closing brace and
  truncated the field list. The parser now skips comment content. Surfaced because
  the template smoke only ran `go build`, never `dockyard validate` — it now runs
  `dockyard validate` so this class of drift is gated.
- **Both templates' READMEs gain a step-by-step build-and-run Quickstart**
  (`dockyard new` → `go run` / `dockyard dev` → `dockyard build` →
  `dockyard install`).

## [1.7.0] - 2026-06-02

### Changed

- **`dockyard-bridge`'s `ui/` wire layer is now pinned to the vendored official
  `@modelcontextprotocol/ext-apps` schema. (D-182)** The bridge previously
  hand-transcribed the MCP Apps wire dialect, which drifted silently (the cause
  of the 1.6.1 handshake bugs). The schema is vendored into the repo by upstream
  SHA, and a **wire-conformance test** now `.parse()`s the bridge's outbound wire
  against it — a drift is a failing build, not a blank App in a host. The shipped
  App bundle stays Zod-free and consumers need no schema dependency (the schema
  is referenced only by the bridge's test layer).
- **`HostContext` gains schema-accurate fields (additive).** `containerDimensions`
  now models flexible sizing (`maxWidth`/`maxHeight`) alongside fixed
  `width`/`height`; `styles` gains `css.fonts`; `toolInfo`, `platform`, and
  `deviceCapabilities` match the schema.

### Fixed

- **`dockyard-bridge` advertises `appCapabilities.availableDisplayModes`, not
  `displayModes`. (D-182, item A)** The host's parse silently stripped the
  non-schema `displayModes` key, so it never learned which display modes an App
  supported and fullscreen/pip degradation never worked. The public `displayModes`
  bridge option is unchanged.
- **`dockyard-bridge` handles `ui/resource-teardown` as a request, not a
  notification. (D-182, item B)** A spec host sends teardown as a request and
  waits for the View's response before tearing the iframe down; the bridge now
  responds, then closes. Adds the app-initiated `ui/notifications/request-teardown`
  (`BridgeShell.requestTeardown()`).
- **`dockyard-bridge` applies host fonts. (D-182, item D)** Host-provided
  `styles.css.fonts` CSS is injected into the View document so the host's fonts
  load.
- **`ui/message` and `ui/update-model-context` now send schema-conformant
  content. (D-182 — checkpoint audit)** Both sent a bare-string `content` (and
  `ui/message` allowed a non-`user` role); the schema requires `content:
  ContentBlock[]` (and `role: "user"`), so a spec host would have rejected them.
  `sendMessage` now wraps a string into a text block; `UpdateModelContextParams.content`
  is `ContentBlock[]`. The conformance test now `.parse()`s **every** View→host
  request (open-link, message, request-display-mode, update-model-context), not
  just the handshake.
- **The local inspector consumes the View's `size-changed` and `request-teardown`.
  (D-182, item 4 — checkpoint audit)** It sizes the preview iframe to the App's
  reported content height (mirroring a real host) and remounts on a teardown
  request, instead of silently dropping both.
- **Conformance coverage extended to the full wire (D-182 — second audit pass).**
  The conformance layer now also guards the bridge's **inbound** reads (a
  schema-valid `tool-input`/`tool-result`/`tool-cancelled`/`host-context-changed`
  reaches the App subscriber with every field intact), the **inspector's
  outbound** host→View wire (the reference host's `ui/initialize` result,
  `request-display-mode` result, and notifications `.parse()` clean), and the
  **server-emitted** `_meta.ui` + capability shapes. Inbound notification types
  (`arguments`, `width`/`height`) are now optional to match the schema.

### Packaging

- **`dockyard-bridge/spec`** exposes the vendored ext-apps schema (used by the
  inspector and the bridge's own conformance tests). Its `zod` +
  `@modelcontextprotocol/sdk` imports are provided by the consumer (`devDependencies`
  of both `dockyard-bridge` and `web/inspector`); they are intentionally **not**
  declared as peer dependencies — an optional peer makes a bundler stub it and
  breaks the production build. The package's `.` entry imports no zod, so App
  authors importing only `.` install nothing extra.
- **The local inspector is a faithful, validating spec host. (D-182, item 4)** It
  no longer sends a host→View `ui/notifications/initialized`; it marks itself ready
  when the View sends `initialized`, reads `availableDisplayModes`, and now
  **validates the View's `ui/initialize` against the vendored schema**, rejecting a
  non-spec shape with a JSON-RPC error. This removes the leniency that let the
  1.6.1 View bugs pass locally — the inspector now catches them. The schema is
  shared via a new opt-in `dockyard-bridge/spec` subpath (the package's `.` entry
  stays Zod-free for App consumers).

### Notes

- Dockyard's Tasks×Apps `ui/` notifications (`task-progress`,
  `elicitation-response`) are now explicitly fenced as **Dockyard extensions**
  outside the MCP Apps schema; they function only against a Dockyard-aware host
  (the inspector, or Harbor). (D-183)

## [1.6.1] - 2026-06-01

### Fixed

- **`dockyard-bridge` `ui/initialize` now uses the MCP Apps `ui/` dialect — a
  spec-compliant host no longer rejects the View handshake. (D-179)** The View's
  `ui/initialize` request sent base-MCP `{capabilities:{appCapabilities},
  clientInfo}`; the MCP Apps host (`@modelcontextprotocol/ext-apps`) validates the
  request against a strict schema requiring top-level `{appInfo, appCapabilities,
  protocolVersion}` (`appInfo` REQUIRED). The mismatch made the host return a
  JSON-RPC error for the first handshake message, so `connect()` rejected, `ready`
  never became true, and an otherwise-correct App rendered blank with no visible
  error. The bridge now sends the `ui/` dialect shape. (Hosts only spoke this
  dialect; the local inspector accepted the base-MCP shape, which is why this
  passed locally.) The public `clientInfo` bridge option is unchanged.

- **`dockyard-bridge` SENDS `ui/notifications/initialized` rather than awaiting it.
  (D-180)** The handshake waited to *receive* `ui/notifications/initialized`
  before resolving `ready`. Per the JSON-RPC/MCP lifecycle (and the ext-apps
  reference View) the View is the initiator and *sends* `initialized` after the
  `ui/initialize` result, then is ready. A spec-compliant host never sends a
  View→host message, so the old code deadlocked. An inbound `initialized` from a
  non-spec host is now ignored.

- **`dockyard-bridge` reports View content size to the host via
  `ui/notifications/size-changed`. (D-181)** The bridge only ever *received*
  `size-changed` (host→View); it never measured or reported its own content
  height. A spec-compliant host sizes the App iframe from the View's report;
  without it the iframe collapses to ~0px and the App looks blank even after it
  paints. The bridge now runs a `ResizeObserver` and emits a de-duplicated
  `size-changed` on ready and on every change, torn down in `close()`.

## [1.6.0] - 2026-05-30

### Changed

- **`_meta.ui.domain` is now a host-supplied verbatim value; server-side
  auto-derivation is retired. (Behaviour change — minor.)** The MCP Apps spec
  makes `domain` host-dependent — the host *mints* the dedicated iframe origin
  and documents its format; a server copies it verbatim or leaves it empty.
  `App.Domain` is emitted on `resources/read` **byte-for-byte**; Dockyard no
  longer synthesises Claude's `{hash}.claudemcpcontent.com` subdomain (which a
  local connector rejects). **What changes for you:** a project that set
  `HostProfile: "claude"` + `Domain` previously got a derived
  `claudemcpcontent.com` origin and now gets its `Domain` verbatim — set `Domain`
  to the exact origin your host documents for a verified remote deployment, or
  leave it empty for the host's default per-conversation origin. `App.HostProfile`
  and `App.ServerURL` are **deprecated** (retained, ignored for derivation); the
  pluggable host-profile seam stays for a future host-blessed transform. The
  default scaffold and templates set no `Domain`, so they are unaffected. (D-176)

- **A stdio-only server that sets a `Domain` now warns at startup.** A dedicated
  origin is honoured only on a remote connector; a local (stdio) connector
  ignores it. `ServeStdio` logs a loud `slog.Warn` naming the App;
  `HTTPHandler` does not. (D-176)

- **The product templates scaffold the html-style
  `ui://<server>/<app>/index.html` resource URI.** This matches the reference MCP
  Apps SDK convention. The framework treats the `ui://` URI as an opaque string,
  so this is a convention + docs change only — an existing project's
  `ui://<server>/<app>` URI keeps working. (D-178)

### Added

- **A server-level opt-in to additionally emit the deprecated flat tool-UI
  `_meta` key.** `server.Options{EmitLegacyToolUIMeta: true}` makes every
  UI-bearing tool registered through the `runtime/tool` builder carry the
  deprecated flat key alongside the canonical nested `_meta.ui.resourceUri`, for
  a host that still reads the flat form. The default (off) is unchanged
  RFC-compliant nested-only output; the 2026-01-26 spec marks the flat form
  deprecated, so Dockyard never emits it by default. (D-177)

## [1.5.0] - 2026-05-29

### Changed

- **The frontend packages are renamed to unscoped names: `@dockyard/bridge` →
  `dockyard-bridge`, `@dockyard/ui` → `dockyard-ui`.** They publish under an
  unscoped personal-account name (the `@dockyard` org scope was unownable and
  blocked the v1.4.0 npm publish). An App's imports change accordingly
  (`import { createBridge } from 'dockyard-bridge'`); the templates and the
  `attach-a-ui-resource` skill are updated to match. Nothing was ever published
  under `@dockyard`, so there is no deprecation to manage. The internal
  inspector frontend keeps its `@dockyard/inspector` workspace name (it is never
  published). (D-174)

- **`Builder.UI` gained an optional visibility variadic** —
  `.UI(appName, tool.VisibilityApp)` sets `_meta.ui.visibility` for a UI-only
  action tool; omitting it keeps the spec default (model + app). New
  `tool.VisibilityModel` / `tool.VisibilityApp` consts. **Behaviour change:** a
  `.UI("name")` that references no registered App now returns a typed error at
  `Register` (previously a silent no-op) — register the App (`apps.Register`)
  before the tool. A correctly-ordered project is unaffected. (D-173)

### Fixed

- **A framework-wide wiring audit (the same class as the `_meta.ui` bug) fixed
  three declared-but-unwired seams:**
  - **`require_spec_compliance` is now enforced.** The quality flag was
    declared, scaffolded `true`, and documented "enforced by `dockyard
    validate`", but no consumer read it — the spec-compliance check ran
    unconditionally, so toggling the flag did nothing. It now gates the check
    (opt-out), consistent with the other `quality.*` gates. All shipped
    manifests set it `true`, so no real project changes behaviour. (D-175)
  - **`@dockyard/bridge`'s `ui/resource-teardown` now tears the View down.**
    The notification was documented as triggering `BridgeShell.close()` but was
    never dispatched — a production host sending it would leak the bridge's
    listeners/transport and leave `ready` stuck `true`. It now calls `close()`.
  - **The bridge retains the negotiated `protocolVersion` + `hostInfo`** from
    the `ui/initialize` result (exposed as `bridge.protocolVersion` /
    `bridge.hostInfo`); `protocol.ts` promised retention but both were
    discarded.
- **`tool.New[...].UI(appName).Register(srv)` now emits the tool→App link.**
  The builder previously dropped it silently — the registered tool carried no
  `_meta.ui.resourceUri` (RFC §7.1), so a host that renders MCP Apps showed the
  text fallback instead of the App. The builder now resolves the App's name to
  its `ui://` URI (via a new `server.AppLink` seam recorded by `apps.Register`)
  and emits `_meta.ui` at `Register`. The `analytics-widgets` template is fixed
  automatically (no template change). (D-173)

## [1.4.0] - 2026-05-29

### Added

- **`@dockyard/bridge` and `@dockyard/ui` are published to npm.** A
  scaffolded UI project's `web/` now resolves them from npm with **no
  `--dockyard-path` and no local Dockyard checkout** — `dockyard new
  --template analytics-widgets` then `cd web && npm install` just works. The
  packages set `publishConfig.access: "public"`, track the repo version, and
  publish from a gated, idempotent tag-push job (verified by `npm pack` + a
  scaffold-install build first). `--dockyard-path` reverts to a pure
  build-from-source convenience (D-172).
- **Bridge View-side task-progress channel.** `@dockyard/bridge` exposes a
  typed `bridge.onTaskProgress((p) => …)` subscription so an MCP App's card
  can render a live progress value (e.g. "62%") for a long-running task,
  fed by a new `ui/notifications/task-progress` host→View notification
  (RFC §8.4). The Dockyard runtime emits each `TaskHandle.Progress` /
  `TaskHandle.Status` call as an `obs/v1` `task.progress` `progress`-phase
  event; the inspector forwards those to the App preview, so the channel is
  demoable through `dockyard inspect`. A host that does not forward progress
  degrades cleanly — the subscriber simply never fires (D-171).

### Changed

- **`obs/v1` `task.progress` payload gained an optional `fraction` field**
  (the task's completion fraction in [0, 1] at a mid-flight progress point).
  This is an **additive** change to the `obs/v1` contract — existing
  consumers that do not read it are unaffected, the schema version stays
  `dockyard.obs/v1`, and the golden tests pin the new shape (D-171).

## [1.3.0] - 2026-05-29

### Added

- `dockyard new --here` — scaffold into an existing **non-empty** directory
  (e.g. one you already `git init`-ed). Existing files are left untouched;
  a scaffold output that would overwrite a file is refused, never silently
  overwritten.

### Changed

- **The `require_fixtures` and `require_contract_tests` quality gates are
  now enforced** by `dockyard validate` (previously declared but inert).
  `require_fixtures` is UI-scoped — each tool with a `ui:` app must ship
  inspector fixtures (`fixtures/<tool>/*.json`); a non-UI tool needs none.
  `require_contract_tests` requires the project to carry at least one
  `*_test.go`. **Behaviour change:** a project that turned a gate on but
  does not satisfy it (a UI tool with no fixtures, or a project with no
  test) now fails `dockyard validate` where it previously passed. A freshly
  scaffolded project — blank or template — stays green.
- **`dockyard new` pins the CLI's version into the scaffolded `go.mod`**
  (instead of the `v0.0.0` placeholder) when the CLI knows its release
  version, so a project that drops the local `replace` directive resolves
  the published module without a hand edit. Released binaries and
  `go install …@vX.Y.Z` now also report their real version.

### Fixed

- `dockyard new`'s "directory not empty" error now **names the entries** it
  found (so a hidden `.git/` or `.gitignore` is visible as the cause) and
  points at `--here`.

## [1.2.0] - 2026-05-29

### Added

- `dockyard new --no-postgen` — opt out of the new post-scaffold steps
  (for hermetic / air-gapped / CI runs, or to run them yourself).

### Changed

- **`dockyard new` now runs `go mod tidy` + `dockyard generate` for you
  at scaffold time**, so a fresh project — blank or `--template` —
  reaches a green `dockyard validate` on the first try with no manual
  command. The steps are best-effort: a failure (e.g. no module-proxy
  reach) prints a warning and the manual fallback rather than failing the
  scaffold. Opt out with `--no-postgen`.
- **Release notes now carry an auto-generated commit supplement.** A
  GitHub Release body is the hand-authored `CHANGELOG.md` section
  followed by a Conventional-Commits-derived list of what landed
  (`feat` → Added, `fix` → Fixed, the rest → Changed; `docs`/`chore`/
  `test`/`ci`/`build`/`style` dropped). The hand-authored prose stays the
  canonical narrative; the supplement is appended on a tag push only.

## [1.1.0] - 2026-05-26

### Added

- `dockyard dev` now **auto-attaches the inspector** as a third
  supervised child alongside the Go server and Vite. The inspector
  URL is printed to stdout once it is reachable. Opt out with
  `--no-inspector` (for CI / headless dev runs). The dev loop pins
  the supervised Go server to HTTP on `127.0.0.1:8080` by default
  so the inspector has a known MCP base URL to attach to; a
  developer who already exported `DOCKYARD_TRANSPORT` /
  `DOCKYARD_HTTP_ADDR` wins. Closes the v1.0.0 deferral; decisions
  D-161 (the auto-attach seam), D-162 (the in-process choice).
- The inspector grows a **Prompts rail tab** that lists the
  attached server's registered MCP prompts and lets an operator
  invoke `prompts/get` against one. Two new operator-initiated
  client-shaped backend endpoints — `GET /api/prompts` (read-only
  `prompts/list`) and `POST /api/prompts/get` (one short-lived
  MCP client session per click) — back it. Closes the v1.0.0
  deferral; decision D-163.
- New CLI flags on `dockyard dev`: `--no-inspector` (skip the
  supervised inspector child) and `--inspector-addr` (override the
  inspector's loopback bind; default `127.0.0.1:0`).
- **Scaffold + `dockyard run` auto-wire the Tasks engine when the
  manifest declares task-supporting tools** (D-164). Whenever the
  project's manifest declares any tool with `task_support: optional`
  or `task_support: required`, the scaffolded `main.go` now
  constructs `tasks.NewInMemoryStore()` + `tasks.NewEngine(...)` and
  attaches it via `server.Options{Tasks: engine}` — no hand edit
  required. A new `scaffold.Options.ExampleToolTaskSupport` field
  lets a caller choose the example tool's declaration; the renderer
  branches on it. The blank scaffold (whose example tool declares
  `task_support: forbidden`) and the `analytics-widgets` template
  (whose tools all declare `forbidden`) keep their engine-free
  `main.go` — zero overhead. `dockyard run` reads the project's
  manifest at start time and warns when the manifest declares task
  support but `main.go` does not appear to wire the engine.
- **`HostProfile.RequiresServerURL() bool`** (D-165). A new method
  on the `runtime/apps.HostProfile` interface declares whether the
  profile's domain derivation requires a non-empty server URL — the
  Claude profile returns `true` (it binds the signed origin to the
  server URL per D-063/D-064); the generic pass-through profile
  returns `false`. The capability-degradation testgate category
  consults the method to exercise each profile honestly, replacing
  the synthetic-URL workaround D-145 recorded.

### Changed

- **`HostProfile` interface gains `RequiresServerURL`.** This is
  additive for callers, breaking for an out-of-tree
  implementer — they must add the one-line method. The semver minor
  framing follows D-159; the change is documented in D-165.
- **The scaffold's example-tool manifest now writes the explicit
  `task_support:` declaration** rather than always writing the
  literal string "forbidden". The default (the no-template
  scaffold's `task_support: forbidden`) is unchanged; a custom
  `ExampleToolTaskSupport` flows through to the rendered YAML.
- **`scripts/preflight.sh` discovers `vN.N-wave-*.sh` smoke scripts**
  alongside the per-phase smoke scripts. Post-V1 release waves are
  not phase-paired by drift-audit (a wave is not a phase) but their
  smoke checks still run on every preflight (D-164).

### Removed

- **The `syntheticServerURL` constant in
  `internal/testgate/categories.go`.** Retired by D-165 — the
  capability category now consults
  `HostProfile.RequiresServerURL()` to exempt signing profiles from
  the empty-URL derivation rather than fabricating a placeholder
  URL to dodge the invariant.

## [1.0.0] - 2026-05-25

The first stable release of Dockyard — a Go-native framework for
production-grade MCP Servers and MCP Apps. One CGo-free static binary
(the `dockyard` CLI), one app runtime library every generated server
imports, a contract-first codegen pipeline, the MCP Apps + Tasks
extensions implemented server-side, an intrinsic observability
protocol the runtime emits natively, a local inspector, two product-
pattern templates, eight agent skills, and a published technical-
documentation site.

This entry is the developer-meets-V1 story, framed by the four
binding properties the design is built on. The phase-by-phase log
lives in [`docs/plans/`](docs/plans/); the settled architectural
decisions in [`docs/decisions.md`](docs/decisions.md).

### Highlights — the four binding properties

Dockyard's V1 design is held together by four non-negotiable
properties. Every shipped subsystem traces back to one of them; a
change that would weaken any of them is rejected.

- **P1 — Contract-first.** A tool's input and output are typed Go
  structs. JSON Schema, TypeScript types, and fixtures are
  *generated*, never hand-written. `dockyard validate` fails on
  stale or drifted generated output, so server↔UI drift is caught
  by the toolchain before it reaches a user. No hand-written
  contract schema lives anywhere in the repo and no PR that
  introduces one will merge.
- **P2 — Observability is a protocol.** The runtime emits **Logbook**,
  Dockyard's canonical event stream (wire format identifier: `obs/v1`).
  The inspector and any future multi-server console are pure clients of
  that contract; no component reads runtime internals to observe.
  OpenTelemetry export is an *optional* adapter, off by default — never
  a prerequisite to see what your server is doing locally.
- **P3 — Forward-compatibility by isolation.** Every MCP extension
  wire format lives in exactly one package
  (`internal/protocolcodec`). A spec bump is a vendored-snapshot
  update + a regenerate-and-diff in that one package; handler-
  facing and manifest-facing APIs never see a raw protocol struct.
  A boundary test walks the whole module to enforce it.
- **P4 — Server-side only.** Dockyard builds MCP *servers* and
  Apps. Harbor owns the MCP client. The one client-shaped
  component — the inspector — is a local, dev-mode-gated,
  localhost-bound test surface; it refuses any non-loopback bind
  before its listener opens. There is no production MCP client in
  the shipped artifact.

### The runtime

The Dockyard app runtime is a Go library every generated server
imports. The generated server's `main.go` stays thin; the runtime
carries the weight.

- **`runtime/server`** — the MCP server core, built on the official
  `modelcontextprotocol/go-sdk`. Stdio and streamable-HTTP
  transports; the explicit `HTTPSecurity` posture
  (DNS-rebinding, Origin/Content-Type, cross-origin protections
  set deliberately, never inherited from SDK defaults); the typed
  handler runtime (`Result[Out]`, the `content` / `structuredContent`
  split, edge validation of incoming arguments); the
  `guardHandler` panic recovery that turns a handler panic into a
  typed error result, never a server crash. W3C TraceContext
  extraction on inbound HTTP so a Dockyard handler's span nests
  natively under a calling Harbor agent's `execute_tool` span.
  Prompts support via `AddPrompt` with Logbook carrier events.
- **`runtime/apps`** — the MCP Apps extension server-side
  (`io.modelcontextprotocol/ui`, spec revision 2026-01-26).
  `ui://` resource registration with the
  `text/html;profile=mcp-app` MIME type, `_meta.ui` on tools
  (nested form) and on resource-read responses (CSP, domain,
  permissions); the `extensions` capability negotiation; plain-MCP
  graceful degradation when a host does not advertise the
  extension. UI auto-discovery convention lifts a `.svelte` file
  under `web/src/apps/` into a `ui://` resource. Pluggable host
  profiles auto-derive `_meta.ui.domain` — including Claude's
  SHA-256 signed `claudemcpcontent.com` origin — without a
  hardcoded host matrix.
- **`runtime/tasks`** — the MCP Tasks extension server-side
  (`io.modelcontextprotocol/tasks`, experimental). The
  five-status lifecycle (`working`, `input_required`, `completed`,
  `failed`, `cancelled`); `tasks/*` JSON-RPC routing; the
  `CreateTaskResult` substitution for task-augmented `tools/call`;
  the durable `TaskStore` on the `Store` seam; the `TaskHandle`
  handler API (progress, status messages, cooperative cancellation,
  `input_required`-driven elicitation); crypto-strong (≥128-bit)
  task IDs; auth-context binding that rejects cross-context access;
  per-requestor concurrency caps; a TTL purge sweep. The
  `tasks/*` transport mount joins onto `runtime/server` via the
  `server.Options.Tasks` engine attachment.
- **`runtime/obs`** — the Logbook implementation (wire format
  identifier: `obs/v1`), Dockyard's canonical, versioned observability
  event protocol. A non-blocking headless emitter (a slow consumer
  never stalls the runtime); the in-memory ring buffer; the
  out-of-band localhost SSE sink the inspector consumes; the optional
  OTel adapter (MCP semconv: `mcp.*` / `gen_ai.*` attributes) for
  export to an external observability stack; the MCP `logging` →
  Logbook `log`-event bridge so a Dockyard server still speaks
  standard MCP logging to any client. Shape + size capture by default
  — secrets and PII never leak into the event stream; full-content
  capture is opt-in and redaction-aware.
- **`runtime/store`** — the persistence seam. V1 driver:
  `modernc.org/sqlite` (pure-Go, CGo-free); an in-memory driver
  for stdio single-user apps. Forward-only migrations applied
  through an explicit `MigrationSet` (no process-global mutable
  registry); two stores migrate concurrently from independent
  sets with no shared state. The shared conformance suite every
  driver must pass.
- **`internal/protocolcodec`** — the one and only importer of MCP
  extension wire formats. Versioned codecs keyed on the negotiated
  `protocolVersion`; encoders emit only current spec shapes;
  decoders tolerate the deprecated flat `_meta["ui/resourceUri"]`
  shape on read but never emit it. The Apps spec
  (2026-01-26) and the Tasks experimental schema are vendored
  into `docs/specifications/`, pinned by upstream commit SHA + date.

### The CLI — nine verbs

The `dockyard` binary ships nine subcommands. Each one closes a
DX gap that hand-rolled MCP server development leaves open.

- **`dockyard new`** — scaffold a new project. The first-class path
  is `dockyard new <name>` with no flag: a blank but working MCP
  server (one manifest, one example contract-first tool, the
  generated artifacts, a runnable `main.go`, a contract test).
  Templates are optional product-pattern showcases:
  `--template analytics-widgets` and `--template approval-flows`.
- **`dockyard generate`** — run the Design A codegen pipeline
  (Go contract structs → JSON Schema + TypeScript types).
  Idempotent: a rerun with no contract change is a byte-identical
  no-op.
- **`dockyard validate`** — the quality gate. Manifest, schemas,
  tool↔UI mappings, MIME, spec compliance, UI states,
  stale-codegen drift. Exits non-zero on any build blocker.
- **`dockyard dev`** — the embedded edit-feedback loop. One
  `fsnotify` watcher choreographing a Go-server restart on a
  `.go` change, an in-process codegen re-run on a contract
  change, and a supervised Vite dev server. One process tree,
  one Ctrl-C teardown. No external `air` / `wgo` dependency.
- **`dockyard build`** — the build pipeline. Regenerate contracts
  → run validate gate (a build blocker fails the build —
  P1 at build time) → `vite build` the project's `web/` UI →
  `go build` one CGo-free static binary per cross-compile target
  with the UI embedded via `//go:embed all:dist` → SHA-256
  checksum sidecar per artifact. The matrix is darwin/linux/windows
  × amd64/arm64.
- **`dockyard run`** — run the built server at a chosen transport
  (`stdio` or `http`). The selection is at run time, not baked into
  the binary; one artifact serves all three deployment modes.
- **`dockyard install`** — write the host's MCP config (Claude
  Desktop, Cursor) and verify a real MCP `initialize` handshake.
  The boot check is a throwaway localhost-bound dev-only spawn —
  the test-only client carve-out, never a long-lived production
  MCP client.
- **`dockyard test`** — the contract + compliance gate. Runs as
  one command: `go test`, the contract-first assertions, the
  fixture/golden snapshots, MCP spec compliance against the
  vendored specs, capability-degradation tests. Exits non-zero on
  a regression in any gating category.
- **`dockyard inspect`** — attach the inspector to a running MCP
  server. Standalone form: `dockyard inspect --url
  http://127.0.0.1:8080`. The inspector is dev-mode-gated,
  localhost-only, and operator-initiated only.

### The inspector

Dockyard's local debug surface — the lone client-shaped component.
It is the test-only client carve-out the P4 boundary leaves room
for: dev-mode-gated, localhost-bound (refuses any non-loopback
bind before the listener opens), and operator-initiated only.

- **Sandboxed App rendering.** Renders an App in a sandboxed iframe
  through the same `ui/` postMessage host bridge a production host
  would use — the dialect is imported verbatim from
  `@dockyard/bridge`, never forked.
- **Live Logbook stream.** A read-only fan-out subscriber to the
  out-of-band SSE sink. The full event stream — `tool.call`,
  `resource.read`, `prompt.get`, `app.load`, `app.bridge`,
  `host.compat`, `log`, `server.lifecycle`, `task.progress` — in
  one place.
- **The JSON-RPC log.** Every framed call + response, bounded; the
  inspector's wire-protocol view.
- **Fixtures, contract-driven.** The six UI states
  (`happy` / `empty` / `error` / `permission` / `slow` / `large`)
  drive the App's six visual conditions. Built from the tool's
  generated output contract (P1: never hand-written); on-disk
  project fixtures override the synthetic ones when present.
- **Capability-set emulation.** Toggle Apps on/off, Tasks on/off,
  display modes per host — render an App as a host that does or
  does not negotiate a capability. The framework's
  capability-driven degradation is exercisable from the UI.
- **Operator-initiated `tools/call`.** Drive a tool by hand from the
  inspector's Tools panel — fill the schema-derived form, press
  Invoke. One client-shaped operation per UI action; gated by the
  same loopback bind as the rest of the inspector.
- **Tasks Timeline.** Walk a task's five-status lifecycle as a
  timeline; the `input_required` round-trip is visible end to end.
- **Verdicts.** Contract-drift, schema-validation, spec-compliance
  results surfaced as `ok` / `warn` / `error` chips — sourced from
  the same `internal/validate.Run` engine `dockyard validate`
  consumes, never reimplemented.

### The shared design system

`web/ui/` is the single Svelte component inventory every Dockyard
frontend surface composes — the inspector, the template App UIs,
the Svelte bridge shell, the docs site, and (post-V1) the
multi-server console. This rule was set up front to avoid the
late, costly remediation Harbor's design-system divergence caused.

- A typed component inventory: `AppShell`, `PageHeader`,
  `FilterBar`, `DataTable`, `Pagination`, `RailCard`, `StatusChip`,
  the four-state `PageState` (`Loading` / `Empty` / `Error` /
  `Permission`), `MetricCard`, `JsonInspector`, `Sparkline`,
  `FieldDiff`, …
- Design tokens (`--dy-*` CSS custom properties) as the single
  source of visual truth — no ad-hoc hex or magic-spacing values
  in a component.
- The mandatory four-state page rule: every async region routes
  through `PageState`; the empty and error states carry real copy
  and a working retry action. An empty table with no copy is a
  defect.
- Spec → mockup → build for UI-bearing phases: a page spec, an
  approved visual mockup, then the build.

### The two V1 templates

Templates are optional product-pattern showcases; the blank
no-template scaffold is the first-class path.

- **`analytics-widgets`** — the read-side example. Three
  contract-first widget tools (`create_chart`, `create_table`,
  `create_metric_card`) rendered inline by one Svelte App that
  composes the shared `web/ui/` design system plus the new
  `Sparkline` and the template-local `ChartFrame` (the Apache
  ECharts wrapper). Manifest declares `display_modes: [inline]`;
  host-theme propagation through `hostContext.styles.variables` is
  automatic with an explicit per-call `theme` override; six
  fixtures per tool drive the inspector's switcher.
- **`approval-flows`** — the write-side example, the Tasks × Apps
  showcase. Two contract-first task-augmented tools
  (`request_approval` — generic approve/reject;
  `propose_with_edits` — structured change with user-editable
  fields) and one inline App that renders the human-in-the-loop
  card / form, drives the `input_required` round-trip from inside
  the iframe, and completes the task with the user's decision.
  Bundles three pieces of supporting framework wiring the
  template is the first real product driver of: the bridge's
  typed `elicitation-response` notification, the scaffold's
  `tasks.Engine` attachment when a template declares
  task-supporting tools, and a new shared `FieldDiff` `web/ui`
  component.

### Developer experience

- **Agent skills.** Eight `SKILL.md` files under
  [`skills/`](skills/), authored in the
  [agentskills.io](https://agentskills.io) format, so an AI coding
  agent picks Dockyard up cold and ships:
  `scaffold-a-server`, `add-a-tool`, `attach-a-ui-resource`,
  `define-contracts`, `run-the-dev-loop`, `validate`, `package`,
  `test-with-the-inspector`. Validated by `internal/skillcheck`
  in CI; a malformed `SKILL.md` fails drift-audit.
- **Published docs site.** A VitePress site under
  [`docs/site/`](docs/site/), deployed to GitHub Pages by
  `.github/workflows/docs.yml`. Home, per-template
  getting-started walkthrough, per-surface guides
  (contracts, UI resources, dev loop, validate, packaging,
  inspector), an auto-derived CLI reference (regenerated from
  the cobra command tree by `internal/clidocs`), the agent-skills
  index, and reference pages that transclude the RFC, master
  plan, decisions log, glossary, and design conventions via
  VitePress's `<!--@include: …-->` directive. Dead internal
  links fail the build — the §19 fail-fast.
- **Three worked examples.** Real, in-tree, runnable projects under
  [`examples/`](examples/) — `backend-tools-only`,
  `combined-patterns`, `prompts-demo` — first-class members of the
  in-repo test and coverage matrix.
- **godoc examples.** `runtime/server` and `runtime/tool` carry
  `Example*` functions visible on pkg.go.dev.
- **§19 hygiene rule, mechanically enforced.** A PR that changes
  user-facing surface (a CLI verb, a manifest field, a template,
  the generated-project shape, a public runtime API) updates the
  affected skill(s) and docs page(s) **in the same PR**. The
  `scripts/drift-audit.sh` §19 hook walks the CLI's command tree,
  the templates' `builtin.go` markers, and the examples' `cmd/
  server` markers, and fails the build on a missing skill,
  walkthrough, or examples-index reference.

### Quality bar

The minimum quality bar is enforced by the toolchain, not by a
review checklist.

- **The MCP spec-compliance conformance suite.** Round-trips every
  Apps + Tasks wire shape through `internal/protocolcodec` against
  fixtures derived from the vendored spec snapshots — the
  framework-side proof that Dockyard's wire shapes conform to the
  spec. Cited from the fixture-side headers so a future spec bump
  produces a visible diff.
- **The mechanical coverage gate.** `internal/coveragecheck` parses
  the per-package coverage profile, compares each package to its
  AGENTS.md §11 coverage band (80% new packages; 85% for Store
  drivers and conformance-tested subsystems; 70% CLI / tooling),
  and fails the build on any shortfall. `make coverage` runs in
  CI; a coverage regression is a build failure, not a reviewer's
  catch.
- **Fuzz targets.** `protocolcodec`, `manifest`, `codegen`, the
  JSON-RPC tool-argument frame path, the inspector mux, and the
  Tasks JSON-RPC frame parser all carry Go native `FuzzXxx`
  targets. The seed corpus runs as an ordinary CI test; a longer
  `-fuzz` session runs on demand.
- **Benchmarks.** The obs ring buffer, the `protocolcodec` codecs,
  and the `Store` drivers carry Go `BenchmarkXxx` functions. Run
  on demand via `make bench`; not a CI gate.
- **The pre-commit hook + the preflight gate.** `make preflight` is
  the same gate the pre-commit hook and CI enforce: build, run
  every per-phase smoke script, run drift-audit. Bypassing the
  hook with `--no-verify` is forbidden outside a documented
  emergency.

### Packaging

- **One CGo-free static binary per target.** `dockyard build`
  produces a CGo-free, statically-linked binary with the Svelte
  UI embedded; the same `embed.FS` backs both the `ui://` MCP
  resource handler and the inspector's HTTP preview — there is
  never a second copy of the UI assets.
- **The cross-compile matrix.** `internal/buildpkg` drives the RFC
  §14 cross-compile matrix: darwin / linux / windows × amd64 /
  arm64. Each artifact gets a `.sha256` sidecar (`sha256sum -c`
  compatible).
- **Three deployment modes per artifact.** stdio (local subprocess),
  streamable-HTTP (a service), and Portico-managed — selected at
  run time, not baked in.
- **The release pipeline.** `.github/workflows/release.yml`
  triggers on a `v*` tag push (and `workflow_dispatch` for
  dry-runs): runs `make preflight`, drives the cross-compile
  matrix via `internal/releasebuild`, writes a `checksums.txt`
  aggregate, creates or updates a GitHub Release with the
  artifacts attached and the CHANGELOG section as the body. The
  procedure for cutting a release is documented in
  [`docs/RELEASING.md`](docs/RELEASING.md).

### Security

- Sandboxed App rendering under a deny-by-default CSP; single-file
  bundles are the default. Domains and iframe permissions are
  opt-in via the manifest; a host may further restrict but never
  loosen.
- Crypto-strong (≥128-bit) task IDs; auth-context binding rejects
  cross-context access; `tasks/list` is withheld when requestors
  are not identifiable; enforced max TTL and per-requestor
  concurrency caps.
- HTTP transport: DNS-rebinding, Origin/Content-Type, and
  cross-origin protections set deliberately by Dockyard — never
  inherited from SDK defaults (defaults have flipped between SDK
  releases).
- The inspector is dev-mode-gated, localhost-only,
  operator-initiated only; never a production client and never an
  arbitrary-execution proxy.
- Logbook tool input/output capture defaults to shape+size;
  full-content capture is opt-in and redaction-aware.
- No hardcoded secrets, including in generated code and tests.

### Deferred to V2

The post-V1 backlog is consolidated in
[`docs/V2-BACKLOG.md`](docs/V2-BACKLOG.md). Each item names its
originating decision, the deferral rationale, and the criteria a
future phase or PR would need to meet to claim it.

- **D-088** — enterprise auth (enterprise-managed authorization,
  OAuth client-credentials).
- **D-101** — `dockyard dev`'s inspector auto-attach seam.
- **D-108** — the scaffold's `tasks.Engine` auto-wire for any
  template (or no-template scaffold) that needs the Tasks
  extension. The V1 `approval-flows` template did this directly;
  generalising it lives in V2.
- **D-136** — the third (`inspector`) template slot.
- **D-139** — pre-publish `--dockyard-path` workflow. v1.0.0 makes
  `go install …@v1.0.0` the recommended path; `--dockyard-path`
  stays as the "build from source" alternative.
- The **analytics-widgets / Claude signed-origin** follow-up. The
  capability test uses a synthetic `serverURL` workaround in
  `internal/testgate` (D-145); the underlying improvement — manifest
  `_meta.ui.domain`, or a different host-profile API — is open.
- The **ChatGPT Apps SDK** as a second host protocol.
- The **multi-server fleet console** (a post-V1 pure Logbook
  client fan-in).
- The remaining templates: `document-review`, `task-runner`,
  `artifact-viewer`, `form-tool`, `agent-console`.
- The **Postgres `Store` driver** for distributed / at-scale HTTP
  deployments.
- The **`dockyard publish`** verb (and the open registry behind
  it, if one is built).
- **Signed releases + SLSA provenance** — cosign signing of the
  release artifacts and a SLSA attestation pipeline.
- **A versioned docs tree** — multi-version side-by-side docs
  switching when there are multiple stable releases.

### Acknowledgements

Dockyard is the third product in a three-part ecosystem — Portico
(the MCP gateway), Harbor (the agent framework), and Dockyard
itself (the MCP servers and apps users touch).

The build methodology was doc-driven from day zero: six research
briefs (`docs/research/`) informed `RFC-001-Dockyard.md` (the
design source of truth); the RFC informed a master phase plan
(`docs/plans/README.md`) that decomposed V1 into thirty named
phases (00..30); each phase plan inherited the master plan's
done-definition and shipped its surface only when its smoke script
reported `OK ≥ count(criteria)` and `FAIL = 0` and the preflight
gate stayed green. Every architectural decision is append-only in
[`docs/decisions.md`](docs/decisions.md) (153 settled D-NNN
entries before this PR; D-154..D-160 land with this release).

Built on the official [Go MCP
SDK](https://github.com/modelcontextprotocol/go-sdk), Svelte,
Vite, [tygo](https://github.com/gzuidhof/tygo),
[google/jsonschema-go](https://github.com/google/jsonschema-go),
[cobra](https://github.com/spf13/cobra),
[fsnotify](https://github.com/fsnotify/fsnotify),
[modernc.org/sqlite](https://gitlab.com/cznic/sqlite), and
[VitePress](https://vitepress.dev). Apache-2.0 licensed.

[Unreleased]: https://github.com/hurtener/dockyard/compare/v1.16.0...HEAD
[1.16.0]: https://github.com/hurtener/dockyard/compare/v1.15.0...v1.16.0
[1.15.0]: https://github.com/hurtener/dockyard/compare/v1.14.0...v1.15.0
[1.14.0]: https://github.com/hurtener/dockyard/compare/v1.13.0...v1.14.0
[1.13.0]: https://github.com/hurtener/dockyard/compare/v1.12.0...v1.13.0
[1.12.0]: https://github.com/hurtener/dockyard/compare/v1.11.0...v1.12.0
[1.11.0]: https://github.com/hurtener/dockyard/compare/v1.10.0...v1.11.0
[1.10.0]: https://github.com/hurtener/dockyard/compare/v1.9.0...v1.10.0
[1.9.0]: https://github.com/hurtener/dockyard/compare/v1.8.0...v1.9.0
[1.8.0]: https://github.com/hurtener/dockyard/releases/tag/v1.8.0
[1.7.3]: https://github.com/hurtener/dockyard/releases/tag/v1.7.3
[1.7.2]: https://github.com/hurtener/dockyard/releases/tag/v1.7.2
[1.7.1]: https://github.com/hurtener/dockyard/releases/tag/v1.7.1
[1.7.0]: https://github.com/hurtener/dockyard/releases/tag/v1.7.0
[1.6.1]: https://github.com/hurtener/dockyard/releases/tag/v1.6.1
[1.6.0]: https://github.com/hurtener/dockyard/releases/tag/v1.6.0
[1.5.0]: https://github.com/hurtener/dockyard/releases/tag/v1.5.0
[1.4.0]: https://github.com/hurtener/dockyard/releases/tag/v1.4.0
[1.3.0]: https://github.com/hurtener/dockyard/releases/tag/v1.3.0
[1.2.0]: https://github.com/hurtener/dockyard/releases/tag/v1.2.0
[1.1.0]: https://github.com/hurtener/dockyard/releases/tag/v1.1.0
[1.0.0]: https://github.com/hurtener/dockyard/releases/tag/v1.0.0

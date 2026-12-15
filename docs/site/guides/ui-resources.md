# UI resources (MCP Apps)

An MCP App is a `ui://<server>/<app>/index.html` resource served with MIME
`text/html;profile=mcp-app` — a Svelte page bundled by Vite into a
single HTML file, embedded into the Go binary at build time, and
registered via `runtime/apps`. The Dockyard bridge shell (`web/bridge`)
handles the `ui/` postMessage handshake so your App reads the tool's
structured payload as a typed value and renders.

## The five parts

1. Declare the app in `dockyard.app.yaml`.
2. Wire each tool to the app with `ui: <id>` (manifest) and
   `.UI(appName)` (Go builder).
3. Embed the bundle with `//go:embed all:web/dist`.
4. Author the Svelte App.
5. Build with `dockyard build` — Vite first, then `go build`.

## Manifest declaration

```yaml
apps:
  - id: widgets
    uri: ui://__PROJECT_NAME__/widgets/index.html
    entry: web/src/App.svelte
    display_modes: [inline]
    csp:
      connect: []
      resource: []
    visibility: [model, app]

quality:
  require_loading_state: true
  require_empty_state: true
  require_error_state: true
  require_permission_state: true
  require_fixtures: true
```

`display_modes: [inline]` is the V1 default (decision
[D-126](/reference/decisions)). The empty CSP lists pair with a
single-file bundle (no external origins) and give you the
deny-by-default posture by construction (RFC §7.4).

The `quality:` block turns on the [four-state page rule](/reference/design-conventions)
(AGENTS.md §20): every page renders through loading / empty / error /
permission / ready, and `dockyard validate` fails the build if a
fixture is missing.

## Wire the tool

```yaml
tools:
  - name: create_chart
    description: Render a chart inline in the host.
    input: internal/contracts.CreateChartInput
    output: internal/contracts.CreateChartOutput
    ui: widgets
    task_support: forbidden
```

```go
return tool.New[contracts.CreateChartInput, contracts.CreateChartOutput]("create_chart").
    Describe("Render a chart inline in the host.").
    UI(appName).               // attach to the widgets App
    Handler(handlers.CreateChart).
    Register(srv)
```

## Tools the App calls but that have no view: `.Visibility(...)`

A host that renders MCP Apps embeds the App for every call to a tool that
carries `_meta.ui.resourceUri` — including calls the agent makes. An
agent-facing tool whose result has nothing useful to show inline should not
carry that link. Declare who may call it without a view:

```go
return tool.New[contracts.ListCampaignsInput, contracts.ListCampaignsOutput]("list_campaigns").
    Describe("List campaigns and their status.").
    Visibility(tool.VisibilityModel, tool.VisibilityApp). // agent + App, no inline view
    Handler(handlers.ListCampaigns).
    Register(srv)
```

The tool definition carries `_meta.ui.visibility` only (no `resourceUri`, and
never the flat key below). The agent's call returns a plain result; the App can
still call the tool, because a host gates App-initiated calls on a visibility
that includes `app`. No App has to be registered for it, and its manifest
entry omits `ui:`.

| Builder call | `_meta.ui` on the tool | Use for |
| --- | --- | --- |
| `.UI(appName)` | `{resourceUri}` | a result meant to render inline |
| `.UI(appName, tool.VisibilityApp)` | `{resourceUri, visibility: [app]}` | an App-only action |
| `.Visibility(tool.VisibilityModel, tool.VisibilityApp)` | `{visibility: [model, app]}` | an agent-facing tool the App also calls |

`.UI` and `.Visibility` are mutually exclusive; calling both, calling
`.Visibility()` with no values, or passing a value other than
`tool.VisibilityModel` / `tool.VisibilityApp` fails loudly at `Register`.
([D-207](/reference/decisions))

## Embed + register

```go
//go:embed all:web/dist
var uiBundle embed.FS

const (
    appURI  = "ui://__PROJECT_NAME__/widgets/index.html"
    appName = "widgets"
)

func registerApp(srv *server.Server) error {
    html, err := fs.ReadFile(uiBundle, "web/dist/index.html")
    if err != nil {
        return err
    }
    return apps.Register(srv, apps.App{
        URI:   appURI,
        Name:  appName,
        Title: "__PROJECT_TITLE__ — widgets",
        HTML:  html,
    })
}
```

The `all:` prefix preserves hashed asset names and includes `_` and `.`
files. The single-file bundle pattern is preferred (one HTML file with
inlined assets) — see the `analytics-widgets` template's Vite config for
the canonical setup.

::: tip The `ui://` URI is an opaque string
The html-style `.../index.html` path matches the reference MCP Apps SDK
convention ([D-178](/reference/decisions)). Dockyard treats the URI as an
opaque identifier, so the convention is documentation only — an existing
project's `ui://<server>/<app>` URI keeps working; only the convention moved.
:::

## Dedicated origin (`domain`)

Leave `App.Domain` **empty** unless you have a specific reason to set it. The
host then serves your App from its default per-conversation sandbox origin.

`_meta.ui.domain` is a **host-supplied, verbatim** value
([D-176](/reference/decisions)). The MCP Apps spec makes its format
*host-dependent*: the host **mints** a dedicated sandboxed-iframe origin and
documents it (e.g. a `*.claudemcpcontent.com` or `*.oaiusercontent.com` form);
a server copies that exact string into `App.Domain` and Dockyard emits it
byte-for-byte. Dockyard never synthesises or derives it.

A dedicated origin is honoured only on a **remote (HTTP) connector** — a local
(stdio) connector ignores it. If you set `Domain` on a stdio-only server,
Dockyard logs a loud startup warning naming the App; set it only for a verified
remote deployment. (The former `App.HostProfile` / `App.ServerURL` fields are
deprecated and ignored.)

## Wire-compat: the deprecated flat tool-UI `_meta` key

Dockyard emits the canonical **nested** `_meta.ui.resourceUri` on a tool and, by
default, never the deprecated flat form. For a host that still reads the flat
key, opt in server-wide:

```go
srv, _ := server.New(info, &server.Options{EmitLegacyToolUIMeta: true})
```

Every UI-bearing tool registered through the `tool.New(...).UI(...)` builder then
carries **both** keys (the flat value equals the nested `resourceUri`). Leave it
off (the default) for RFC-compliant nested-only output — the 2026-01-26 spec
marks the flat form deprecated. ([D-177](/reference/decisions))

## Author the Svelte App

```svelte
<script lang="ts">
  import { createBridge } from 'dockyard-bridge';
  import { PageState, type PageStateValue } from 'dockyard-ui';
  import Chart from './widgets/Chart.svelte';
  import Table from './widgets/Table.svelte';

  let pageState = $state<PageStateValue>('loading');
  let payload = $state<{ kind: string } | null>(null);

  // `displayModes` is advertised as appCapabilities.availableDisplayModes —
  // keep it in sync with `display_modes` in dockyard.app.yaml.
  const bridge = createBridge({ displayModes: ['inline'] });

  // The callback receives a CallToolResult; the typed payload is on
  // `structuredContent`.
  bridge.onToolResult<{ kind: string }>((r) => {
    payload = r.structuredContent ?? null;
    pageState = payload ? 'ready' : 'error';
  });

  // Host theme variables (and the rest of hostContext) arrive here.
  bridge.onHostContextChanged((p) => {
    if (p.styles?.variables) applyHostVariables(p.styles.variables);
  });

  bridge.connect().catch(() => (pageState = 'error'));   // run the handshake
</script>

<!-- PageState (dockyard-ui) covers loading / empty / error / ready. -->
<PageState state={pageState}>
  {#if payload?.kind === 'chart'}
    <Chart {...payload} />
  {:else if payload?.kind === 'table'}
    <Table {...payload} />
  {/if}
</PageState>
```

The host theme arrives via `bridge.onHostContextChanged` (`p.styles.variables`),
or the reactive `bridge.hostContext` stores — apply it to your App's root.
Compose the shared `dockyard-ui` inventory (`PageState`, `DataTable`,
`MetricCard`, …) rather than rolling your own primitives.

## Build + verify

```bash
dockyard build
dockyard validate
dockyard inspect --url <server> --dir .
```

The inspector renders your App in a sandboxed iframe (the same CSP
your manifest declares). The App preview fetches the `ui://` resource
via `resources/read` in a short-lived, operator-initiated MCP client
session (decisions [D-103](/reference/decisions),
[D-144](/reference/decisions)); the inspector itself never executes
server side-effects on its own — every mutating call comes from an
explicit UI action.

## Resource cache policy and missing resources

Resource cache metadata is a typed server API, not raw response metadata:

```go
srv, err := server.New(info, &server.Options{
    ResourceListCache: server.CachePolicy{
        TTL:   30 * time.Second,
        Scope: server.CacheScopePublic,
    },
})

content := server.ResourceContent{
    Text: html,
    Cache: server.CachePolicy{
        TTL:   5 * time.Minute,
        Scope: server.CacheScopePrivate,
    },
}
```

`ResourceListCache` applies to both `resources/list` and
`resources/templates/list`; `ResourceContent.Cache` applies to a read. TTLs
must be non-negative whole milliseconds. A read's zero value means immediately
stale and private, so principal-specific content is never shared accidentally.
Use `CacheScopePublic` only when the body is independent of the verified
principal. Legacy protocol responses omit cache metadata.

For a resource template whose requested concrete URI does not exist, wrap or
return `server.ErrResourceNotFound`:

```go
return server.ResourceContent{}, fmt.Errorf(
    "%w: report %q", server.ErrResourceNotFound, id,
)
```

Dockyard maps that sentinel to the protocol-version-appropriate standard error:
`-32602` for `2026-07-28`, while legacy `2025-11-25` keeps `-32002`. Other
handler errors retain their own code and message.

## Troubleshooting: a blank App in the host

If your App renders fine in the inspector but shows as a blank/white area
in a host like Claude Desktop, work through these in order:

- **Use a current `dockyard-bridge` (≥ 1.7.0).** Earlier bridge builds
  spoke a non-spec handshake that a strict host rejected (or deadlocked
  against), and never reported the App's content size — so the host sized
  the iframe to ~0px and the App looked blank with no error. The current
  bridge speaks the host's `ui/` dialect, signals readiness itself, and
  reports its size automatically (decisions
  [D-179](/reference/decisions), [D-180](/reference/decisions),
  [D-181](/reference/decisions)).
- **Check the iframe console for CSP errors.** The App runs under a
  deny-by-default sandbox. A `Refused to connect/load …` error means a
  domain your App reaches at runtime isn't declared — add it to the
  manifest `csp` (`connect` for `fetch`/WebSocket, `resource` for
  scripts/styles/fonts/images).
- **Keep the tool result small.** Very large results can fail to render;
  return only what the App needs as structured output.

## Tasks×Apps is Dockyard-host-only

Live task progress (`onTaskProgress`) and the inline elicitation-response bridge
flow are **Dockyard extensions** — the `ui/notifications/task-progress` and
`ui/notifications/elicitation-response` messages are not part of the MCP Apps
schema. A Dockyard-aware host translates an elicitation response into the
applicable standard protocol operation: retry the original method with core
MRTR `inputResponses` and `requestState`, or send task `inputResponses` through
`tasks/update`. These mechanisms are distinct; task state never carries core
MRTR request state. A stock host (for example Claude Desktop) ignores the
bridge messages — progress never arrives and an elicitation reply is dropped
(decision [D-183](/reference/decisions)). Design an App so its core value works
without them, and treat progress and inline elicitation as enhancements that
light up on a Dockyard host.

## See also

- [`attach-a-ui-resource` agent skill](/agent-skills/)
- [`analytics-widgets` walkthrough](/getting-started/analytics-widgets)
- [`approval-flows` walkthrough](/getting-started/approval-flows)
- [Design conventions](/reference/design-conventions)

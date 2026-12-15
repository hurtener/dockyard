package tool

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/hurtener/dockyard/internal/codegen"
	"github.com/hurtener/dockyard/runtime/apps"
	"github.com/hurtener/dockyard/runtime/server"
)

// Visibility values for a tool's _meta.ui.visibility (RFC §7.1, brief 01 §2.3),
// re-exported from runtime/apps so a tool author sets visibility through the
// builder without importing runtime/apps. VisibilityModel makes a tool callable
// by the agent/model; VisibilityApp makes it callable by a same-server App
// (alone, it is a UI-only action tool). Passing neither to UI leaves visibility
// unspecified — a host treats that as both. Builder.Visibility takes the same
// values for a tool that renders no App view (D-207).
const (
	VisibilityModel = apps.VisibilityModel
	VisibilityApp   = apps.VisibilityApp
)

// Handler is a contract-first tool handler: it receives the typed, decoded and
// schema-validated input and returns a typed Result. Returning a non-nil error
// surfaces as an MCP tool error to the host; a handler must never panic across
// the MCP boundary (AGENTS.md §5, §13).
type Handler[In, Out any] func(ctx context.Context, in In) (Result[Out], error)

// ContinuationHandler is an MRTR-capable handler. It receives typed responses
// and opaque request state without exposing MCP SDK request envelopes.
type ContinuationHandler[In, Out any] func(context.Context, Call[In]) (Result[Out], error)

// Builder declares a single MCP tool in the contract-first style (RFC §6). The
// input and output contract types are bound by New; the fluent methods set the
// remaining metadata; Register generates the schema and installs the tool on a
// server. A Builder is not safe for concurrent use — build a tool, register it,
// then discard the Builder; independent Builders on independent servers may run
// concurrently.
type Builder[In, Out any] struct {
	name                string
	description         string
	ui                  uiDecl
	handler             Handler[In, Out]
	continuationHandler ContinuationHandler[In, Out]

	// runtime is the per-tool handler runtime, created by Register. It is the
	// seam Flags reads. nil before Register.
	runtime *handlerRuntime[In, Out]
}

// New starts a contract-first tool declaration. In must be an object contract;
// Out may be any JSON-representable Go type. name is the tool's wire name and
// is required.
//
// The type parameters are bound here, at construction, rather than by fluent
// .Input[T]()/.Output[T]() methods, because Go does not permit type parameters
// on methods (D-029).
func New[In, Out any](name string) *Builder[In, Out] {
	return &Builder[In, Out]{name: name}
}

// Describe sets the tool description — the hint surfaced to the model.
func (b *Builder[In, Out]) Describe(desc string) *Builder[In, Out] {
	b.description = desc
	return b
}

// UI associates the tool with a ui:// App resource by the App's programmatic
// name (the name passed to apps.Register / the manifest app name). At Register
// time the builder resolves the name to the App's ui:// URI and emits
// _meta.ui.resourceUri on the tool definition (RFC §7.1) — so a host that
// renders MCP Apps links the tool result to its App. The App MUST be
// registered (apps.Register) before the tool, or Register fails loud rather
// than dropping the link silently (D-173).
//
// Optional visibility (VisibilityModel / VisibilityApp) sets
// _meta.ui.visibility: who may invoke the tool. Passing none leaves it
// unspecified, which a host treats as both — the spec default. Pass
// VisibilityApp alone for a UI-only action tool (brief 01 §2.3).
//
//	tool.New[In, Out]("create_chart").UI("widgets")                  // model + app
//	tool.New[In, Out]("save_edits").UI("widgets", tool.VisibilityApp) // app-only
//
// UI and Visibility are mutually exclusive: a tool either renders into an App
// view (UI) or declares its callers without one (Visibility). Calling both is
// a loud error at Register.
func (b *Builder[In, Out]) UI(resourceName string, visibility ...string) *Builder[In, Out] {
	b.ui.setUI(resourceName, visibility)
	return b
}

// Visibility declares who may call the tool — VisibilityModel, VisibilityApp,
// or both — WITHOUT linking it to an App view. At Register the builder emits
// _meta.ui.visibility alone: no _meta.ui.resourceUri and never the deprecated
// flat tool-UI key, whatever Options.EmitLegacyToolUIMeta says (D-207). No App
// needs to be registered.
//
// Use it for an agent-facing tool that has nothing useful to show inline but
// that a same-server App may still call. A host that renders MCP Apps embeds
// the App for a tool result only when the tool carries a resourceUri, so the
// model's call stays a plain text/structured result; a host lets an App call a
// tool only when its visibility includes VisibilityApp, so the App keeps
// working. A tool whose result IS meant to render inline uses UI instead.
//
//	tool.New[In, Out]("list_campaigns").
//		Visibility(tool.VisibilityModel, tool.VisibilityApp) // agent + App, no inline view
//
// At least one value is required, and each must be VisibilityModel or
// VisibilityApp. Calling Visibility with no values, with an unknown value, or
// together with UI is a loud error at Register, and the tool is not installed.
func (b *Builder[In, Out]) Visibility(visibility ...string) *Builder[In, Out] {
	b.ui.setVisibility(visibility)
	return b
}

// Handler sets the tool's handler.
func (b *Builder[In, Out]) Handler(h Handler[In, Out]) *Builder[In, Out] {
	b.handler = h
	b.continuationHandler = nil
	return b
}

// ContinuationHandler sets the MRTR-capable form of the tool handler.
func (b *Builder[In, Out]) ContinuationHandler(h ContinuationHandler[In, Out]) *Builder[In, Out] {
	b.continuationHandler = h
	b.handler = nil
	return b
}

// UIResource reports the ui:// resource name set by UI, or "" if none. It is the
// read seam Phase 06's manifest and Phase 09's Apps layer use to discover the
// tool-to-UI wiring.
func (b *Builder[In, Out]) UIResource() string { return b.ui.resource }

// Name reports the tool's wire name.
func (b *Builder[In, Out]) Name() string { return b.name }

// Schemas returns the generated input and output JSON Schemas for the tool's
// contract types, without registering anything. It is exported so the manifest
// (Phase 06) and the validate command (Phase 18) can obtain a tool's schema
// without a server. The returned schemas are the same ones Register installs.
func (b *Builder[In, Out]) Schemas() (in, out *jsonschema.Schema, err error) {
	in, err = codegen.SchemaFor[In]()
	if err != nil {
		return nil, nil, fmt.Errorf("dockyard/runtime/tool: tool %q input contract: %w", b.name, err)
	}
	out, err = codegen.OutputSchemaFor[Out]()
	if err != nil {
		return nil, nil, fmt.Errorf("dockyard/runtime/tool: tool %q output contract: %w", b.name, err)
	}
	return in, out, nil
}

// Register generates the tool's JSON Schema from its contract types and
// installs the tool on s. The registered tool's input and output schema is the
// generated schema — that is the contract-first guarantee (P1, RFC §6.1).
//
// Register validates the builder is complete and the contract types are valid;
// it returns a typed error rather than panicking on any misuse.
func (b *Builder[In, Out]) Register(s *server.Server) error {
	if s == nil {
		return errors.New("dockyard/runtime/tool: Register on nil server")
	}
	if b.name == "" {
		return errors.New("dockyard/runtime/tool: tool name is required")
	}
	if b.handler == nil && b.continuationHandler == nil {
		return fmt.Errorf("dockyard/runtime/tool: tool %q has no handler", b.name)
	}
	// Resolve _meta.ui before anything is built, so a misdeclared UI link or
	// visibility fails Register without installing the tool.
	meta, err := b.ui.meta(s, "tool", b.name)
	if err != nil {
		return err
	}

	in, out, err := b.Schemas()
	if err != nil {
		return err
	}

	// Build the production handler runtime (Phase 08): it validates incoming
	// arguments against the generated input schema at the catalog edge, runs
	// the handler, and flags oversized or misrouted payloads (RFC §5, §6.3).
	handler := b.continuationHandler
	if handler == nil {
		handler = func(ctx context.Context, call Call[In]) (Result[Out], error) { return b.handler(ctx, call.Input) }
	}
	rt, err := newContinuationHandlerRuntime(b.name, handler, in, DefaultOutputSizeBudget)
	if err != nil {
		return err
	}
	b.runtime = rt

	def := server.ToolDef{Name: b.name, Description: b.description, Meta: meta}
	if err := server.AddToolWithSchemasMRTR(s, def, in, out, rt.serve); err != nil {
		return fmt.Errorf("dockyard/runtime/tool: register tool %q: %w", b.name, err)
	}
	return nil
}

// uiDecl is the _meta.ui declaration a builder accumulates: either an App view
// link (UI — resourceUri plus optional visibility) or a view-less caller
// declaration (Visibility — visibility only, D-207). The two are mutually
// exclusive; uiSet / visibilitySet record which were called, so the conflict
// is reported whatever the call order.
type uiDecl struct {
	resource      string
	uiVisibility  []string
	uiSet         bool
	visibility    []string
	visibilitySet bool
}

func (d *uiDecl) setUI(resourceName string, visibility []string) {
	d.resource = resourceName
	d.uiVisibility = visibility
	d.uiSet = true
}

func (d *uiDecl) setVisibility(visibility []string) {
	d.visibility = append([]string(nil), visibility...)
	d.visibilitySet = true
}

// meta resolves the declaration into the tool definition's _meta (nil when the
// tool declares neither). kind ("tool" / "content tool") and name only shape
// the error text.
func (d *uiDecl) meta(s *server.Server, kind, name string) (map[string]any, error) {
	if d.uiSet && d.visibilitySet {
		return nil, fmt.Errorf("dockyard/runtime/tool: %s %q: .UI(%q) and .Visibility(...) are mutually exclusive — "+
			".UI links an App view (and takes visibility itself); .Visibility declares the callers of a tool "+
			"that renders no view", kind, name, d.resource)
	}
	if d.visibilitySet {
		meta, err := apps.ToolVisibilityMeta(d.visibility...)
		if err != nil {
			return nil, fmt.Errorf("dockyard/runtime/tool: %s %q: .Visibility: %w", kind, name, err)
		}
		return meta, nil
	}
	// When the tool declares a UI link, resolve the App's name to its ui://
	// URI and emit _meta.ui on the tool definition (RFC §7.1; D-173). The App
	// must already be registered (apps.Register before tool registration) — an
	// unresolved name is a loud error, never a silently dropped link (the trap
	// that pre-D-173 .UI() fell into).
	if d.resource == "" {
		return nil, nil
	}
	link, ok := s.AppLinkByName(d.resource)
	if !ok {
		return nil, fmt.Errorf("dockyard/runtime/tool: %s %q: .UI(%q) references no registered App — "+
			"register the App with apps.Register before registering the tool", kind, name, d.resource)
	}
	meta, err := apps.ToolMetaFor(apps.ToolLink{
		ResourceURI: link.URI,
		Visibility:  d.uiVisibility,
		// Thread the server-level opt-in (Options.EmitLegacyToolUIMeta;
		// D-177) so a host that still reads the deprecated flat tool-UI
		// _meta key gets it alongside the nested form. Default off —
		// RFC-compliant nested-only output. The flat key's literal lives
		// only in internal/protocolcodec (P3).
		EmitLegacyResourceURI: s.EmitLegacyToolUIMeta(),
	})
	if err != nil {
		return nil, fmt.Errorf("dockyard/runtime/tool: %s %q: wire _meta.ui: %w", kind, name, err)
	}
	return meta, nil
}

// Flags reports the routing flags — oversized outputs, misrouted UI payloads —
// raised by this tool's handler since Register, newest last (RFC §6.3; D-045).
// A flag is non-fatal: it never failed a tool call, it is recorded for
// inspection. The returned slice is a copy and safe for the caller to retain.
// Flags is safe to call concurrently with in-flight tool calls. It returns nil
// before Register installs the handler runtime.
func (b *Builder[In, Out]) Flags() []Flag {
	if b.runtime == nil {
		return nil
	}
	return b.runtime.snapshotFlags()
}

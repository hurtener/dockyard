package tool_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hurtener/dockyard/internal/protocolcodec"
	"github.com/hurtener/dockyard/runtime/server"
	"github.com/hurtener/dockyard/runtime/tool"
)

// The view-less visibility option (D-207): Builder.Visibility / ContentBuilder.
// Visibility declare who may call a tool WITHOUT linking an App view, so the
// tool definition carries _meta.ui.visibility and nothing else.

func contentRevenueHandler(_ context.Context, in revenueInput) (tool.ContentResult[revenueOutput], error) {
	return tool.ContentResult[revenueOutput]{
		Text:       "revenue for " + in.Period,
		Structured: revenueOutput{Headline: "Revenue: " + in.Period, Total: 1200},
	}, nil
}

// assertVisibilityOnly asserts a discovered tool's _meta carries the nested
// _meta.ui object with exactly the given visibility, no resourceUri, and no
// deprecated flat tool-UI key.
func assertVisibilityOnly(t *testing.T, got *mcpsdk.Tool, want ...string) {
	t.Helper()
	ui := toolUIMeta(t, got.Meta)
	if _, present := ui["resourceUri"]; present {
		t.Errorf("tool %q: _meta.ui.resourceUri = %v, want it absent (no view)", got.Name, ui["resourceUri"])
	}
	if _, present := got.Meta["ui/resourceUri"]; present {
		t.Errorf("tool %q: deprecated flat tool-UI key emitted: %#v", got.Name, got.Meta)
	}
	if len(ui) != 1 {
		t.Errorf("tool %q: _meta.ui = %#v, want only the visibility key", got.Name, ui)
	}
	vis, ok := ui["visibility"].([]any)
	if !ok {
		t.Fatalf("tool %q: _meta.ui.visibility missing or not an array: %#v", got.Name, ui)
	}
	gotVis := make([]string, 0, len(vis))
	for _, v := range vis {
		s, _ := v.(string)
		gotVis = append(gotVis, s)
	}
	if strings.Join(gotVis, ",") != strings.Join(want, ",") {
		t.Errorf("tool %q: _meta.ui.visibility = %v, want %v", got.Name, gotVis, want)
	}
}

// TestBuilderVisibility_WireShape pins the wire shape: _meta.ui.visibility as
// given, no resourceUri, no flat key — even on a server that opts into the
// legacy flat key (D-177), and with no App registered at all.
func TestBuilderVisibility_WireShape(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		visibility []string
		legacy     bool
	}{
		{"model+app", []string{tool.VisibilityModel, tool.VisibilityApp}, false},
		{"model-only", []string{tool.VisibilityModel}, false},
		{"app-only", []string{tool.VisibilityApp}, false},
		{"legacy-opt-in-adds-no-flat-key", []string{tool.VisibilityModel, tool.VisibilityApp}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s, err := server.New(server.Info{Name: "test-app", Version: "0.1.0"},
				&server.Options{Logger: slog.New(slog.DiscardHandler), EmitLegacyToolUIMeta: tc.legacy})
			if err != nil {
				t.Fatalf("server.New: %v", err)
			}
			b := tool.New[revenueInput, revenueOutput]("list_revenue").
				Describe("List revenue lines").
				Visibility(tc.visibility...).
				Handler(revenueHandler)
			if err := b.Register(s); err != nil {
				t.Fatalf("Register: %v", err)
			}
			if b.UIResource() != "" {
				t.Errorf("UIResource() = %q, want empty for a view-less tool", b.UIResource())
			}
			assertVisibilityOnly(t, discoverOne(t, s), tc.visibility...)
		})
	}
}

// TestBuilderVisibility_AppCallableRoundTrip is the round trip a host performs:
// a server carrying an App, an App-only action tool linked with .UI, and an
// agent-facing tool declared with .Visibility(model, app). Over the wire the
// view-less tool decodes (through the same codec a host-side reader mirrors) to
// App-visible with no resource link, while the .UI tool keeps its link — and
// the view-less tool is still callable and returns its structured result.
func TestBuilderVisibility_AppCallableRoundTrip(t *testing.T) {
	t.Parallel()
	s := newServer(t)
	uri := registerRevenueApp(t, s)
	if err := tool.New[revenueInput, revenueOutput]("save_edits").
		Describe("App-only action").
		UI("revenue_card", tool.VisibilityApp).
		Handler(revenueHandler).
		Register(s); err != nil {
		t.Fatalf("Register save_edits: %v", err)
	}
	if err := tool.New[revenueInput, revenueOutput]("list_revenue").
		Describe("Agent-facing read the App also calls").
		Visibility(tool.VisibilityModel, tool.VisibilityApp).
		Handler(revenueHandler).
		Register(s); err != nil {
		t.Fatalf("Register list_revenue: %v", err)
	}

	session := connect(t, s)
	list, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	byName := map[string]*mcpsdk.Tool{}
	for _, tl := range list.Tools {
		byName[tl.Name] = tl
	}
	codec := protocolcodec.CodecFor(protocolcodec.VersionApps20260126)

	viewless, ok := byName["list_revenue"]
	if !ok {
		t.Fatalf("list_revenue not discovered: %v", list.Tools)
	}
	dec, ok, err := codec.DecodeAppsToolMeta(protocolcodec.Meta(viewless.Meta))
	if err != nil || !ok {
		t.Fatalf("decode list_revenue _meta: ok=%v err=%v meta=%#v", ok, err, viewless.Meta)
	}
	if dec.ResourceURI != "" {
		t.Errorf("list_revenue decoded ResourceURI = %q, want empty (no view)", dec.ResourceURI)
	}
	if strings.Join(dec.Visibility, ",") != "model,app" {
		t.Errorf("list_revenue decoded Visibility = %v, want [model app]", dec.Visibility)
	}

	linked, ok := byName["save_edits"]
	if !ok {
		t.Fatalf("save_edits not discovered: %v", list.Tools)
	}
	dec, ok, err = codec.DecodeAppsToolMeta(protocolcodec.Meta(linked.Meta))
	if err != nil || !ok {
		t.Fatalf("decode save_edits _meta: ok=%v err=%v", ok, err)
	}
	if dec.ResourceURI != uri || strings.Join(dec.Visibility, ",") != "app" {
		t.Errorf("save_edits decoded = %+v, want resourceUri %q visibility [app] (UI unchanged)", dec, uri)
	}

	res, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "list_revenue",
		Arguments: map[string]any{"period": "2026-Q4"},
	})
	if err != nil {
		t.Fatalf("CallTool list_revenue: %v", err)
	}
	if res.IsError {
		t.Fatalf("CallTool list_revenue returned a tool error: %#v", res.Content)
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured: %v", err)
	}
	var out revenueOutput
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode structured: %v", err)
	}
	if out.Headline != "Revenue: 2026-Q4" {
		t.Errorf("structured headline = %q, want %q", out.Headline, "Revenue: 2026-Q4")
	}
}

// TestBuilderVisibility_RejectsMisuse: UI and Visibility together (either
// order), an empty Visibility, and an unknown value are loud Register errors
// that install nothing.
func TestBuilderVisibility_RejectsMisuse(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		build   func(*tool.Builder[revenueInput, revenueOutput]) *tool.Builder[revenueInput, revenueOutput]
		wantErr []string
	}{
		{
			name: "ui-then-visibility",
			build: func(b *tool.Builder[revenueInput, revenueOutput]) *tool.Builder[revenueInput, revenueOutput] {
				return b.UI("revenue_card").Visibility(tool.VisibilityModel)
			},
			wantErr: []string{"mutually exclusive", "revenue_card", ".Visibility"},
		},
		{
			name: "visibility-then-ui",
			build: func(b *tool.Builder[revenueInput, revenueOutput]) *tool.Builder[revenueInput, revenueOutput] {
				return b.Visibility(tool.VisibilityModel, tool.VisibilityApp).UI("revenue_card", tool.VisibilityApp)
			},
			wantErr: []string{"mutually exclusive", "revenue_card"},
		},
		{
			name: "empty-visibility",
			build: func(b *tool.Builder[revenueInput, revenueOutput]) *tool.Builder[revenueInput, revenueOutput] {
				return b.Visibility()
			},
			wantErr: []string{"at least one", ".Visibility"},
		},
		{
			name: "unknown-value",
			build: func(b *tool.Builder[revenueInput, revenueOutput]) *tool.Builder[revenueInput, revenueOutput] {
				return b.Visibility(tool.VisibilityModel, "agent")
			},
			wantErr: []string{`"agent"`},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := newServer(t)
			registerRevenueApp(t, s) // the App exists: only the declaration is wrong
			err := tc.build(tool.New[revenueInput, revenueOutput]("list_revenue").
				Handler(revenueHandler)).Register(s)
			if err == nil {
				t.Fatal("Register must fail")
			}
			for _, want := range tc.wantErr {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not mention %q", err, want)
				}
			}
			if !strings.Contains(err.Error(), "list_revenue") {
				t.Errorf("error %q does not name the tool", err)
			}
			if len(s.Tools()) != 0 {
				t.Errorf("a failed Register must not install the tool; tools = %v", s.Tools())
			}
		})
	}
}

// TestContentBuilderVisibility covers the same option on the complete-only
// content builder: the view-less wire shape, and the loud mutual exclusion.
func TestContentBuilderVisibility(t *testing.T) {
	t.Parallel()

	t.Run("wire-shape", func(t *testing.T) {
		t.Parallel()
		s := newServer(t)
		b := tool.NewContent[revenueInput, revenueOutput]("revenue_snapshot").
			Describe("Revenue snapshot").
			Visibility(tool.VisibilityModel, tool.VisibilityApp).
			Handler(contentRevenueHandler)
		if err := b.Register(s); err != nil {
			t.Fatalf("Register: %v", err)
		}
		if b.Name() != "revenue_snapshot" || b.UIResource() != "" {
			t.Errorf("Name()/UIResource() = %q/%q, want revenue_snapshot/empty", b.Name(), b.UIResource())
		}
		assertVisibilityOnly(t, discoverOne(t, s), tool.VisibilityModel, tool.VisibilityApp)
	})

	t.Run("ui-link-unchanged", func(t *testing.T) {
		t.Parallel()
		s := newServer(t)
		uri := registerRevenueApp(t, s)
		b := tool.NewContent[revenueInput, revenueOutput]("revenue_snapshot").
			UI("revenue_card", tool.VisibilityApp).
			Handler(contentRevenueHandler)
		if err := b.Register(s); err != nil {
			t.Fatalf("Register: %v", err)
		}
		if b.UIResource() != "revenue_card" {
			t.Errorf("UIResource() = %q, want revenue_card", b.UIResource())
		}
		if ui := toolUIMeta(t, discoverOne(t, s).Meta); ui["resourceUri"] != uri {
			t.Errorf("_meta.ui.resourceUri = %v, want %q", ui["resourceUri"], uri)
		}
	})

	t.Run("mutually-exclusive", func(t *testing.T) {
		t.Parallel()
		s := newServer(t)
		registerRevenueApp(t, s)
		err := tool.NewContent[revenueInput, revenueOutput]("revenue_snapshot").
			Visibility(tool.VisibilityModel).
			UI("revenue_card").
			Handler(contentRevenueHandler).
			Register(s)
		if err == nil || !strings.Contains(err.Error(), "mutually exclusive") ||
			!strings.Contains(err.Error(), "content tool") {
			t.Fatalf("Register error = %v, want a content-tool mutual-exclusion error", err)
		}
		if len(s.Tools()) != 0 {
			t.Errorf("a failed Register must not install the tool; tools = %v", s.Tools())
		}
	})

	t.Run("unregistered-app-fails-loud", func(t *testing.T) {
		t.Parallel()
		s := newServer(t)
		err := tool.NewContent[revenueInput, revenueOutput]("revenue_snapshot").
			UI("nope").
			Handler(contentRevenueHandler).
			Register(s)
		if err == nil || !strings.Contains(err.Error(), "nope") || !strings.Contains(err.Error(), "apps.Register") {
			t.Fatalf("Register error = %v, want the fail-loud unregistered-App error", err)
		}
	})
}

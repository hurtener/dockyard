package tool_test

import (
	"bytes"
	"context"
	"sync/atomic"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hurtener/dockyard/runtime/tool"
)

// TestContentBuilderFlagsMisroutedText proves the content path records the same
// non-fatal routing flags as Builder: model-facing Text that is itself a JSON
// payload raises FlagMisroutedContent without failing the call, and Flags
// returns a copy the caller may retain.
func TestContentBuilderFlagsMisroutedText(t *testing.T) {
	t.Parallel()
	s := newServer(t)
	b := tool.NewContent[revenueInput, revenueOutput]("revenue_json").
		Handler(func(_ context.Context, in revenueInput) (tool.ContentResult[revenueOutput], error) {
			return tool.ContentResult[revenueOutput]{
				Text:       `{"headline":"Revenue: ` + in.Period + `"}`,
				Structured: revenueOutput{Headline: "Revenue: " + in.Period},
			}, nil
		})
	if b.Flags() != nil {
		t.Fatalf("Flags() before Register = %v, want nil", b.Flags())
	}
	if err := b.Register(s); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if b.Flags() != nil {
		t.Fatalf("Flags() before any call = %v, want nil", b.Flags())
	}
	res, err := connect(t, s).CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "revenue_json",
		Arguments: map[string]any{"period": "2026-Q4"},
	})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if res.IsError {
		t.Fatalf("a routing flag must not fail the call: %#v", res.Content)
	}
	flags := b.Flags()
	if len(flags) != 1 || flags[0].Kind != tool.FlagMisroutedContent || flags[0].Tool != "revenue_json" {
		t.Fatalf("Flags() = %v, want one misrouted-content flag for revenue_json", flags)
	}
	flags[0].Tool = "mutated"
	if b.Flags()[0].Tool != "revenue_json" {
		t.Error("Flags() must return a copy, not the runtime's slice")
	}
}

// TestContentBuilderRejectsInvalidArguments proves the content path validates
// arguments against the generated input schema at the edge: a call missing a
// required field is a tool error and never reaches the handler.
func TestContentBuilderRejectsInvalidArguments(t *testing.T) {
	t.Parallel()
	s := newServer(t)
	var called atomic.Bool
	if err := tool.NewContent[revenueInput, revenueOutput]("revenue_snapshot").
		Handler(func(context.Context, revenueInput) (tool.ContentResult[revenueOutput], error) {
			called.Store(true)
			return tool.ContentResult[revenueOutput]{Text: "ok"}, nil
		}).Register(s); err != nil {
		t.Fatalf("Register: %v", err)
	}
	res, err := connect(t, s).CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "revenue_snapshot",
		Arguments: map[string]any{"region": "emea"}, // period is required
	})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if !res.IsError {
		t.Fatalf("a call missing a required argument must be a tool error: %#v", res.Content)
	}
	if called.Load() {
		t.Error("the handler ran on arguments that fail the input schema")
	}
}

// TestBuilderContinuationHandlerServesCall proves the MRTR-capable handler form
// registers and serves an ordinary call with the decoded input.
func TestBuilderContinuationHandlerServesCall(t *testing.T) {
	t.Parallel()
	s := newServer(t)
	if err := tool.New[revenueInput, revenueOutput]("revenue_continuation").
		Visibility(tool.VisibilityModel).
		ContinuationHandler(func(_ context.Context, call tool.Call[revenueInput]) (tool.Result[revenueOutput], error) {
			return tool.Result[revenueOutput]{
				Text:       "revenue for " + call.Input.Period,
				Structured: revenueOutput{Headline: "Revenue: " + call.Input.Period},
			}, nil
		}).Register(s); err != nil {
		t.Fatalf("Register: %v", err)
	}
	res, err := connect(t, s).CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "revenue_continuation",
		Arguments: map[string]any{"period": "2026-Q4"},
	})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if res.IsError || len(res.Content) == 0 {
		t.Fatalf("CallTool result = %#v, want a successful result", res)
	}
	if text, ok := res.Content[0].(*mcpsdk.TextContent); !ok || text.Text != "revenue for 2026-Q4" {
		t.Errorf("content[0] = %#v, want the handler's text", res.Content[0])
	}
}

// TestSchemaReExports proves the public schema re-exports a scaffolded
// project's generator uses produce schemas, and that MarshalSchema is
// byte-deterministic.
func TestSchemaReExports(t *testing.T) {
	t.Parallel()
	in, err := tool.InputSchemaFor[revenueInput]()
	if err != nil || in == nil {
		t.Fatalf("InputSchemaFor = %v, %v", in, err)
	}
	out, err := tool.OutputSchemaFor[revenueOutput]()
	if err != nil || out == nil {
		t.Fatalf("OutputSchemaFor = %v, %v", out, err)
	}
	first, err := tool.MarshalSchema(in)
	if err != nil {
		t.Fatalf("MarshalSchema: %v", err)
	}
	second, err := tool.MarshalSchema(in)
	if err != nil {
		t.Fatalf("MarshalSchema: %v", err)
	}
	if !bytes.Equal(first, second) || !bytes.Contains(first, []byte(`"period"`)) {
		t.Errorf("MarshalSchema not deterministic or missing the contract field:\n%s\n%s", first, second)
	}
}

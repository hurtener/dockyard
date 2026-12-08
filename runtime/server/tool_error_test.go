package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hurtener/dockyard/runtime/server"
)

// domainError mirrors how an application's own error type opts in: it
// implements ErrorClass() string without importing runtime/server.
type domainError struct {
	Code    string `json:"error"`
	Message string `json:"message"`
}

func (e *domainError) Error() string { return e.Code + ": " + e.Message }

func (e *domainError) ErrorClass() string {
	if e.Code == "not_found" {
		return "not_found"
	}
	return ""
}

type idIn struct {
	ID string `json:"id,omitempty"`
}

// toolErrorServer registers one tool per error shape the classification must
// handle, and one that succeeds.
func toolErrorServer(t *testing.T) *server.Server {
	t.Helper()
	s := newTestServer(t)
	tools := map[string]func(context.Context, idIn) (echoOut, error){
		"classified": func(context.Context, idIn) (echoOut, error) {
			return echoOut{}, server.ClassifyError(errors.New("not_found: the resource could not be found"), server.ErrorClassNotFound)
		},
		"wrapped": func(context.Context, idIn) (echoOut, error) {
			inner := server.ClassifyError(errors.New("rate limited"), server.ErrorClassTransient)
			return echoOut{}, fmt.Errorf("graph call: %w", inner)
		},
		"domain": func(context.Context, idIn) (echoOut, error) {
			return echoOut{}, &domainError{Code: "not_found", Message: "The resource could not be found."}
		},
		"domain_unmapped": func(context.Context, idIn) (echoOut, error) {
			return echoOut{}, &domainError{Code: "graph_error", Message: "upstream said no"}
		},
		"plain": func(context.Context, idIn) (echoOut, error) {
			return echoOut{}, errors.New("something broke")
		},
		"unknown_class": func(context.Context, idIn) (echoOut, error) {
			return echoOut{}, server.ClassifyError(errors.New("odd"), server.ErrorClass("teapot"))
		},
		"panics": func(context.Context, idIn) (echoOut, error) {
			panic("handler bug")
		},
		"ok": func(_ context.Context, in idIn) (echoOut, error) {
			return echoOut{Echo: in.ID}, nil
		},
	}
	for name, fn := range tools {
		if err := server.AddTool(s, server.ToolDef{Name: name, Description: name}, fn); err != nil {
			t.Fatalf("AddTool %s: %v", name, err)
		}
	}
	return s
}

// harborError reads `_meta.harbor.error` from a result's raw `_meta` JSON.
func harborError(t *testing.T, meta map[string]any) (class, message string, ok bool) {
	t.Helper()
	raw, err := json.Marshal(meta)
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		Harbor *struct {
			Error *struct {
				Class   string `json:"class"`
				Message string `json:"message"`
			} `json:"error"`
		} `json:"harbor"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	if wire.Harbor == nil || wire.Harbor.Error == nil {
		return "", "", false
	}
	return wire.Harbor.Error.Class, wire.Harbor.Error.Message, true
}

func callTool(t *testing.T, session *mcpsdk.ClientSession, name string, args any) *mcpsdk.CallToolResult {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool %s: %v", name, err)
	}
	return res
}

func resultText(res *mcpsdk.CallToolResult) string {
	var out string
	for _, c := range res.Content {
		if text, ok := c.(*mcpsdk.TextContent); ok {
			out += text.Text
		}
	}
	return out
}

func TestToolError_ClassOnTheWire(t *testing.T) {
	t.Parallel()
	session := connect(t, toolErrorServer(t))

	for _, tc := range []struct {
		tool      string
		wantClass string // "" = no classification
		wantText  string
	}{
		{"classified", "not_found", "not_found: the resource could not be found"},
		{"wrapped", "transient", "graph call: rate limited"},
		{"domain", "not_found", "not_found: The resource could not be found."},
		{"domain_unmapped", "", "graph_error: upstream said no"},
		{"plain", "", "something broke"},
		{"unknown_class", "", "odd"},
		{"panics", "", ""},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			res := callTool(t, session, tc.tool, map[string]any{"id": "42"})
			if !res.IsError {
				t.Fatalf("isError = false, want a tool error")
			}
			if tc.wantText != "" && resultText(res) != tc.wantText {
				t.Fatalf("content = %q, want %q (the class must not change the text)", resultText(res), tc.wantText)
			}
			class, message, ok := harborError(t, res.Meta)
			if tc.wantClass == "" {
				if ok {
					t.Fatalf("_meta.harbor.error = %s/%q, want none", class, message)
				}
				return
			}
			if !ok || class != tc.wantClass || message != tc.wantText {
				t.Fatalf("_meta.harbor.error = %q/%q (present %v), want %q/%q", class, message, ok, tc.wantClass, tc.wantText)
			}
		})
	}

	// A successful call carries no error classification.
	res := callTool(t, session, "ok", map[string]any{"id": "42"})
	if res.IsError {
		t.Fatalf("ok tool failed: %s", resultText(res))
	}
	if _, _, ok := harborError(t, res.Meta); ok {
		t.Fatal("successful result carries _meta.harbor.error")
	}
}

// The 2026-07-28 stateless lifecycle re-encodes results after the
// classification middleware; the class must survive that.
func TestToolError_ClassSurvivesModernLifecycle(t *testing.T) {
	t.Parallel()
	s := toolErrorServer(t)
	h, err := s.HTTPHandler(&server.HTTPOptions{ProtocolMode: server.Stateless20260728, Security: server.DefaultHTTPSecurity()})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)

	result := callToolResult(t, ts, "classified")
	var isError bool
	if err := json.Unmarshal(result["isError"], &isError); err != nil || !isError {
		t.Fatalf("isError = %s, want true", result["isError"])
	}
	var meta map[string]any
	if err := json.Unmarshal(result["_meta"], &meta); err != nil {
		t.Fatalf("_meta: %v (%s)", err, result["_meta"])
	}
	if class, _, ok := harborError(t, meta); !ok || class != "not_found" {
		t.Fatalf("_meta = %s, want harbor.error.class not_found", result["_meta"])
	}
}

// One shared server, many concurrent calls: each result carries the class of
// its own handler error, never another call's.
func TestToolError_ConcurrentCallsKeepTheirOwnClass(t *testing.T) {
	t.Parallel()
	session := connect(t, toolErrorServer(t))
	const n = 100
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			tool, want := "classified", "not_found"
			switch i % 3 {
			case 1:
				tool, want = "wrapped", "transient"
			case 2:
				tool, want = "plain", ""
			}
			res, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: tool, Arguments: map[string]any{"id": fmt.Sprint(i)}})
			if err != nil {
				errs <- fmt.Errorf("call %d: %w", i, err)
				return
			}
			class, _, ok := harborError(t, res.Meta)
			if (want == "") == ok || class != want {
				errs <- fmt.Errorf("call %d (%s): class %q present %v, want %q", i, tool, class, ok, want)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestClassifyError(t *testing.T) {
	t.Parallel()
	if server.ClassifyError(nil, server.ErrorClassNotFound) != nil {
		t.Fatal("ClassifyError(nil) != nil")
	}
	base := errors.New("gone")
	err := server.ClassifyError(base, server.ErrorClassNotFound)
	if err.Error() != "gone" || !errors.Is(err, base) {
		t.Fatalf("ClassifyError changed the error: %v", err)
	}
	var classified server.ClassifiedError
	if !errors.As(fmt.Errorf("ctx: %w", err), &classified) || classified.ErrorClass() != "not_found" {
		t.Fatal("class not found through a wrap")
	}
	for _, c := range []server.ErrorClass{"invalid_argument", "validation", "authorization", "not_found", "conflict", "tool_domain", "transient", "provider_unavailable"} {
		if !c.Valid() {
			t.Errorf("%s not valid", c)
		}
	}
	for _, c := range []server.ErrorClass{"", "teapot", "NOT_FOUND"} {
		if c.Valid() {
			t.Errorf("%q valid", c)
		}
	}
}

type requiredIn struct {
	DriveID string `json:"driveId"`
}

// Arguments the SDK rejects before the handler runs (input schema, decode)
// are an argument error by construction: they are classified
// invalid_argument without reading their text, and the handler never runs.
func TestToolError_SDKArgumentRejectionIsInvalidArgument(t *testing.T) {
	t.Parallel()
	s := newTestServer(t)
	var calls sync.Map
	if err := server.AddTool(s, server.ToolDef{Name: "lookup"}, func(_ context.Context, in requiredIn) (echoOut, error) {
		calls.Store(in.DriveID, true)
		return echoOut{}, errors.New("handler failure without a class")
	}); err != nil {
		t.Fatal(err)
	}
	session := connect(t, s)
	for name, args := range map[string]any{
		"missing required field": map[string]any{},
		"wrong type":             map[string]any{"driveId": 42},
		"unknown field":          map[string]any{"driveId": "b!d", "extra": true},
	} {
		res := callTool(t, session, "lookup", args)
		class, _, ok := harborError(t, res.Meta)
		if !res.IsError || !ok || class != "invalid_argument" {
			t.Errorf("%s: isError=%v class=%q present=%v, want invalid_argument", name, res.IsError, class, ok)
		}
	}
	// A handler error after the SDK accepted the arguments is not an
	// argument rejection: without a class it stays unclassified.
	res := callTool(t, session, "lookup", map[string]any{"driveId": "b!d"})
	if _, _, ok := harborError(t, res.Meta); !res.IsError || ok {
		t.Fatalf("handler error: isError=%v classified=%v, want an unclassified error", res.IsError, ok)
	}
	if _, ran := calls.Load("b!d"); !ran {
		t.Fatal("valid call never reached the handler")
	}
}

package tool_test

import (
	"context"
	"errors"
	"testing"

	"github.com/hurtener/dockyard/runtime/server"
	"github.com/hurtener/dockyard/runtime/tool"
)

// An argument error reports itself as invalid_argument, so a host reading
// the tool-error class knows the same call fails until its arguments change.
func TestArgumentErrorIsClassifiedInvalidArgument(t *testing.T) {
	t.Parallel()

	err := tool.NewHandlerRuntimeForTest(t).ValidateForTest(context.Background(), `{"period": 42}`)
	var classified server.ClassifiedError
	if !errors.As(err, &classified) {
		t.Fatalf("argument error %v does not report an error class", err)
	}
	if got := server.ErrorClass(classified.ErrorClass()); got != server.ErrorClassInvalidArgument || !got.Valid() {
		t.Fatalf("class = %q, want %q", got, server.ErrorClassInvalidArgument)
	}
}

// On the wire, schema-violating arguments are rejected by the SDK before the
// handler runs; the result is classified invalid_argument all the same.
func TestInvalidArgumentsAreClassifiedOnTheWire(t *testing.T) {
	t.Parallel()
	s := newServer(t)
	if err := tool.New[ratedInput, revenueOutput]("rated").
		Handler(func(context.Context, ratedInput) (tool.Result[revenueOutput], error) {
			return tool.Result[revenueOutput]{Text: "ok"}, nil
		}).
		Register(s); err != nil {
		t.Fatalf("Register: %v", err)
	}
	for _, args := range []string{`{"period": 123}`, `{}`, `{"period": null}`, `{"period": "2026-Q1", "unknown": true}`} {
		res := callWithRawArgs(t, s, "rated", args)
		harbor, _ := res.Meta["harbor"].(map[string]any)
		errObj, _ := harbor["error"].(map[string]any)
		if !res.IsError || errObj["class"] != "invalid_argument" {
			t.Errorf("%s: isError=%v _meta=%v, want harbor.error.class invalid_argument", args, res.IsError, res.Meta)
		}
	}
}

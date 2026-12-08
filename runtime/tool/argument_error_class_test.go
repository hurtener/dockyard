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

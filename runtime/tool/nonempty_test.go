package tool_test

import (
	"context"
	"testing"

	"github.com/hurtener/dockyard/runtime/tool"
)

type lookupInput struct {
	DriveID string `json:"driveId" dockyard:"nonempty"`
}

// An empty value for a dockyard:"nonempty" field is rejected before the
// handler runs; a non-empty one reaches it.
func TestNonEmptyFieldRejectedOnTheWire(t *testing.T) {
	t.Parallel()
	s := newServer(t)
	called := make(chan string, 2)
	if err := tool.New[lookupInput, revenueOutput]("lookup").
		Handler(func(_ context.Context, in lookupInput) (tool.Result[revenueOutput], error) {
			called <- in.DriveID
			return tool.Result[revenueOutput]{Text: "ok"}, nil
		}).
		Register(s); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if res := callWithRawArgs(t, s, "lookup", `{"driveId": ""}`); !res.IsError {
		t.Fatalf("empty driveId accepted: %+v", res)
	}
	if res := callWithRawArgs(t, s, "lookup", `{"driveId": "b!d"}`); res.IsError {
		t.Fatalf("valid driveId rejected: %+v", res)
	}
	close(called)
	var got []string
	for id := range called {
		got = append(got, id)
	}
	if len(got) != 1 || got[0] != "b!d" {
		t.Fatalf("handler saw %v, want only the non-empty call", got)
	}
}

package codegen_test

import (
	"errors"
	"testing"

	"github.com/hurtener/dockyard/internal/codegen"
)

type itemID string

// nonEmptyInput exercises the dockyard:"nonempty" tag on a required string,
// an optional string, a named string type and a nullable string.
type nonEmptyInput struct {
	DriveID  string  `json:"driveId" dockyard:"nonempty" jsonschema:"the drive ID"`
	ItemID   itemID  `json:"itemId" dockyard:"nonempty"`
	FileURL  string  `json:"fileUrl,omitempty" dockyard:"nonempty"`
	Revision *string `json:"revision,omitempty" dockyard:"nonempty"`
	Note     string  `json:"note,omitempty"`
	// Same named type as ItemID, untagged: must stay unconstrained.
	ParentID itemID `json:"parentId,omitempty"`
}

func TestNonEmpty_RejectsEmptyStrings(t *testing.T) {
	t.Parallel()
	s, err := codegen.SchemaFor[nonEmptyInput]()
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := s.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		input map[string]any
		valid bool
	}{
		{"all set", map[string]any{"driveId": "b!d", "itemId": "42", "fileUrl": "https://x", "revision": "1"}, true},
		{"optional fields absent", map[string]any{"driveId": "b!d", "itemId": "42"}, true},
		{"nullable field null", map[string]any{"driveId": "b!d", "itemId": "42", "revision": nil}, true},
		{"untagged field empty", map[string]any{"driveId": "b!d", "itemId": "42", "note": ""}, true},
		{"untagged field of a tagged type empty", map[string]any{"driveId": "b!d", "itemId": "42", "parentId": ""}, true},
		{"required field empty", map[string]any{"driveId": "", "itemId": "42"}, false},
		{"named type empty", map[string]any{"driveId": "b!d", "itemId": ""}, false},
		{"optional field present but empty", map[string]any{"driveId": "b!d", "itemId": "42", "fileUrl": ""}, false},
		{"nullable field empty", map[string]any{"driveId": "b!d", "itemId": "42", "revision": ""}, false},
	} {
		err := resolved.Validate(tc.input)
		if (err == nil) != tc.valid {
			t.Errorf("%s: validate err = %v, want valid=%v", tc.name, err, tc.valid)
		}
	}
}

type nonEmptyOnInt struct {
	Count int `json:"count" dockyard:"nonempty"`
}

type nonEmptyOnSlice struct {
	IDs []string `json:"ids" dockyard:"nonempty"`
}

type nonEmptyJSONString struct {
	N int64 `json:"n,string" dockyard:"nonempty"`
}

type unknownDockyardOption struct {
	ID string `json:"id" dockyard:"nonemtpy"`
}

// A misplaced or misspelled tag fails generation loudly instead of
// producing an unconstrained schema.
func TestDockyardTag_InvalidUseFailsLoudly(t *testing.T) {
	t.Parallel()
	for name, gen := range map[string]func() error{
		"int":            func() error { _, err := codegen.SchemaFor[nonEmptyOnInt](); return err },
		"slice":          func() error { _, err := codegen.SchemaFor[nonEmptyOnSlice](); return err },
		"json ,string":   func() error { _, err := codegen.SchemaFor[nonEmptyJSONString](); return err },
		"unknown option": func() error { _, err := codegen.SchemaFor[unknownDockyardOption](); return err },
	} {
		if err := gen(); !errors.Is(err, codegen.ErrInvalidContract) {
			t.Errorf("%s: err = %v, want ErrInvalidContract", name, err)
		}
	}
}

// nonEmptyTree takes the recursive generation path.
type nonEmptyTree struct {
	ID       string         `json:"id" dockyard:"nonempty"`
	Children []nonEmptyTree `json:"children,omitempty"`
}

func TestNonEmpty_RecursiveContract(t *testing.T) {
	t.Parallel()
	s, err := codegen.SchemaFor[nonEmptyTree]()
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := s.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := resolved.Validate(map[string]any{"id": "root", "children": []any{map[string]any{"id": "leaf"}}}); err != nil {
		t.Fatalf("valid tree rejected: %v", err)
	}
	if err := resolved.Validate(map[string]any{"id": ""}); err == nil {
		t.Fatal("empty root id accepted")
	}
	if err := resolved.Validate(map[string]any{"id": "root", "children": []any{map[string]any{"id": ""}}}); err == nil {
		t.Fatal("empty child id accepted")
	}
}

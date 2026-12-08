package protocolcodec

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestToolErrorClassification_RoundTrip(t *testing.T) {
	t.Parallel()
	base := Meta{"other": "kept", metaKeyToolErrorNamespace: map[string]any{"trace": "kept-too"}}
	out, err := EncodeToolErrorClassification(base, ToolErrorClassification{Class: "not_found", Message: "not_found: gone"})
	if err != nil {
		t.Fatal(err)
	}
	if _, aliased := base[metaKeyToolErrorNamespace].(map[string]any)[metaKeyToolError]; aliased {
		t.Fatal("encode mutated the caller's _meta")
	}
	raw, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"harbor":{"error":{"class":"not_found","message":"not_found: gone"},"trace":"kept-too"},"other":"kept"}`
	if string(raw) != want {
		t.Fatalf("wire = %s\nwant  %s", raw, want)
	}
	var decodedMeta Meta
	if err := json.Unmarshal(raw, &decodedMeta); err != nil {
		t.Fatal(err)
	}
	got, ok, err := DecodeToolErrorClassification(decodedMeta)
	if err != nil || !ok || got != (ToolErrorClassification{Class: "not_found", Message: "not_found: gone"}) {
		t.Fatalf("decode = %+v %v %v", got, ok, err)
	}
}

func TestToolErrorClassification_NilBase(t *testing.T) {
	t.Parallel()
	out, err := EncodeToolErrorClassification(nil, ToolErrorClassification{Class: "transient", Message: "slow down"})
	if err != nil {
		t.Fatal(err)
	}
	got, ok, err := DecodeToolErrorClassification(out)
	if err != nil || !ok || got.Class != "transient" {
		t.Fatalf("decode = %+v %v %v", got, ok, err)
	}
}

func TestToolErrorClassification_Malformed(t *testing.T) {
	t.Parallel()
	if _, err := EncodeToolErrorClassification(Meta{metaKeyToolErrorNamespace: "not an object"}, ToolErrorClassification{Class: "not_found"}); !errors.Is(err, ErrMalformedMeta) {
		t.Fatalf("encode over a non-object namespace: err = %v, want ErrMalformedMeta", err)
	}
	for name, meta := range map[string]Meta{
		"namespace not an object": {metaKeyToolErrorNamespace: 1},
		"error not an object":     {metaKeyToolErrorNamespace: map[string]any{metaKeyToolError: "x"}},
		"class not a string":      {metaKeyToolErrorNamespace: map[string]any{metaKeyToolError: map[string]any{"class": 1, "message": "m"}}},
		"message missing":         {metaKeyToolErrorNamespace: map[string]any{metaKeyToolError: map[string]any{"class": "not_found"}}},
	} {
		if _, ok, err := DecodeToolErrorClassification(meta); !ok || !errors.Is(err, ErrMalformedMeta) {
			t.Errorf("%s: present=%v err=%v, want present + ErrMalformedMeta", name, ok, err)
		}
	}
	for name, meta := range map[string]Meta{
		"no _meta":            nil,
		"no namespace":        {"other": 1},
		"namespace, no error": {metaKeyToolErrorNamespace: map[string]any{"trace": 1}},
	} {
		if _, ok, err := DecodeToolErrorClassification(meta); ok || err != nil {
			t.Errorf("%s: present=%v err=%v, want absent", name, ok, err)
		}
	}
}

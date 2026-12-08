package protocolcodec

import "fmt"

// _meta keys of the tool-error classification, `_meta.harbor.error`. The
// namespace and object shape are the ones Harbor — the reference MCP client
// (RFC §7.5) — reads to decide whether an isError tool result is worth
// retrying. Other hosts ignore an unknown `_meta` key, so emitting it is
// additive. Defined once, here, so the wire shape lives only at this seam (P3).
const (
	metaKeyToolErrorNamespace = "harbor"
	metaKeyToolError          = "error"
	toolErrorKeyClass         = "class"
	toolErrorKeyMessage       = "message"
)

// ToolErrorClassification is the class and message of a tool execution error,
// as carried on an isError CallToolResult's `_meta`.
type ToolErrorClassification struct {
	// Class is one of the tool-error classes the runtime accepts
	// (invalid_argument, validation, authorization, not_found, conflict,
	// tool_domain, transient, provider_unavailable). The codec does not
	// interpret it; the runtime validates it before encoding.
	Class string
	// Message is the human-readable error text, the same text the result's
	// content carries.
	Message string
}

// EncodeToolErrorClassification returns a copy of base with the
// classification set at `_meta.harbor.error`. Other keys of base, and other
// keys of an existing `_meta.harbor` object, are preserved. A non-object
// `_meta.harbor` value is reported as ErrMalformedMeta rather than overwritten.
func EncodeToolErrorClassification(base Meta, c ToolErrorClassification) (Meta, error) {
	out := base.clone()
	if out == nil {
		out = Meta{}
	}
	namespace := map[string]any{}
	if existing, ok := out[metaKeyToolErrorNamespace]; ok {
		object, isObject := existing.(map[string]any)
		if !isObject {
			return nil, fmt.Errorf("%w: _meta.%s is %T, not an object", ErrMalformedMeta, metaKeyToolErrorNamespace, existing)
		}
		for k, v := range object {
			namespace[k] = v
		}
	}
	namespace[metaKeyToolError] = map[string]any{
		toolErrorKeyClass:   c.Class,
		toolErrorKeyMessage: c.Message,
	}
	out[metaKeyToolErrorNamespace] = namespace
	return out, nil
}

// DecodeToolErrorClassification reads `_meta.harbor.error`. The boolean
// reports whether the key is present; a present but malformed value is
// reported as ErrMalformedMeta.
func DecodeToolErrorClassification(meta Meta) (ToolErrorClassification, bool, error) {
	raw, ok := meta[metaKeyToolErrorNamespace]
	if !ok {
		return ToolErrorClassification{}, false, nil
	}
	namespace, ok := raw.(map[string]any)
	if !ok {
		return ToolErrorClassification{}, true, fmt.Errorf("%w: _meta.%s is %T, not an object", ErrMalformedMeta, metaKeyToolErrorNamespace, raw)
	}
	rawError, ok := namespace[metaKeyToolError]
	if !ok {
		return ToolErrorClassification{}, false, nil
	}
	object, ok := rawError.(map[string]any)
	if !ok {
		return ToolErrorClassification{}, true, fmt.Errorf("%w: _meta.%s.%s is %T, not an object", ErrMalformedMeta, metaKeyToolErrorNamespace, metaKeyToolError, rawError)
	}
	class, classOK := object[toolErrorKeyClass].(string)
	message, messageOK := object[toolErrorKeyMessage].(string)
	if !classOK || !messageOK {
		return ToolErrorClassification{}, true, fmt.Errorf("%w: _meta.%s.%s needs string class and message", ErrMalformedMeta, metaKeyToolErrorNamespace, metaKeyToolError)
	}
	return ToolErrorClassification{Class: class, Message: message}, true, nil
}

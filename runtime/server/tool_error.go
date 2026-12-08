package server

import (
	"context"
	"errors"
	"log/slog"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hurtener/dockyard/internal/protocolcodec"
)

// ErrorClass names what kind of failure a tool handler's error is, so a host
// can decide whether calling the tool again could succeed. A handler error
// that carries a class (see [ClassifiedError]) is still returned to the host
// as an MCP tool error (`isError: true`) with the error text as content; the
// class is added to the result's `_meta`, where a host that understands it
// (Harbor reads `_meta.harbor.error`) can act on it and any other host
// ignores it.
type ErrorClass string

// The error classes. Only these values are emitted; a handler error that
// reports any other class is returned unclassified.
const (
	// ErrorClassInvalidArgument: the arguments are wrong. The same call fails
	// again; the caller must change the arguments.
	ErrorClassInvalidArgument ErrorClass = "invalid_argument"
	// ErrorClassValidation: the request is well formed but fails a domain
	// validation rule. The same call fails again.
	ErrorClassValidation ErrorClass = "validation"
	// ErrorClassAuthorization: the caller lacks the permission, scope or
	// consent the call needs. It can succeed after a grant or re-consent.
	ErrorClassAuthorization ErrorClass = "authorization"
	// ErrorClassNotFound: the target does not exist. The same call fails
	// again.
	ErrorClassNotFound ErrorClass = "not_found"
	// ErrorClassConflict: the target's current state rejects the call (a
	// precondition, an edit conflict). The same call fails again until the
	// state changes.
	ErrorClassConflict ErrorClass = "conflict"
	// ErrorClassToolDomain: any other refusal the tool's own rules make. The
	// same call fails again.
	ErrorClassToolDomain ErrorClass = "tool_domain"
	// ErrorClassTransient: a temporary failure (throttling, a timeout, a
	// briefly unavailable dependency). Calling again may succeed.
	ErrorClassTransient ErrorClass = "transient"
	// ErrorClassProviderUnavailable: the service behind the tool is down.
	// Calling again later may succeed.
	ErrorClassProviderUnavailable ErrorClass = "provider_unavailable"
)

// Valid reports whether c is one of the defined error classes.
func (c ErrorClass) Valid() bool {
	switch c {
	case ErrorClassInvalidArgument, ErrorClassValidation, ErrorClassAuthorization,
		ErrorClassNotFound, ErrorClassConflict, ErrorClassToolDomain,
		ErrorClassTransient, ErrorClassProviderUnavailable:
		return true
	default:
		return false
	}
}

// ClassifiedError is a tool handler error that reports its [ErrorClass].
// ErrorClass returns a plain string so a domain error type can implement the
// interface without importing this package. It is found anywhere in the
// returned error's chain (errors.As), so wrapping a classified error with
// fmt.Errorf("...: %w", err) keeps its class.
type ClassifiedError interface {
	error
	ErrorClass() string
}

// ClassifyError returns err with class attached, for a handler whose error
// type does not implement [ClassifiedError] itself. The returned error keeps
// err's text and unwraps to err. A nil err returns nil.
func ClassifyError(err error, class ErrorClass) error {
	if err == nil {
		return nil
	}
	return &classifiedError{err: err, class: class}
}

type classifiedError struct {
	err   error
	class ErrorClass
}

func (e *classifiedError) Error() string      { return e.err.Error() }
func (e *classifiedError) Unwrap() error      { return e.err }
func (e *classifiedError) ErrorClass() string { return string(e.class) }

// toolErrorClassMiddleware adds `_meta.harbor.error` to a tools/call error
// result whose handler error reports a valid [ErrorClass]. It must run inside
// every middleware that re-encodes results, so it sees the SDK's
// *CallToolResult: the SDK keeps the handler's error on that result
// (GetError), which is how the class survives the SDK flattening the error to
// text content.
//
// A panic, an unclassified error, or an unknown class leaves the result
// untouched: an absent classification is honest, a guessed one is not.
func toolErrorClassMiddleware(log *slog.Logger) mcpsdk.Middleware {
	return func(next mcpsdk.MethodHandler) mcpsdk.MethodHandler {
		return func(ctx context.Context, method string, req mcpsdk.Request) (mcpsdk.Result, error) {
			result, err := next(ctx, method, req)
			if err != nil || method != "tools/call" {
				return result, err
			}
			res, ok := result.(*mcpsdk.CallToolResult)
			if !ok || res == nil || !res.IsError {
				return result, nil
			}
			var classified ClassifiedError
			if !errors.As(res.GetError(), &classified) {
				return result, nil
			}
			class := ErrorClass(classified.ErrorClass())
			if !class.Valid() {
				log.WarnContext(ctx, "dockyard: tool error reports an unknown error class; sent unclassified",
					slog.String("tool", toolNameOf(req)),
					slog.String("class", string(class)))
				return result, nil
			}
			meta, encodeErr := protocolcodec.EncodeToolErrorClassification(protocolcodec.Meta(res.Meta),
				protocolcodec.ToolErrorClassification{Class: string(class), Message: res.GetError().Error()})
			if encodeErr != nil {
				log.WarnContext(ctx, "dockyard: tool error class not added to the result",
					slog.String("tool", toolNameOf(req)),
					slog.String("error", encodeErr.Error()))
				return result, nil
			}
			res.Meta = mcpsdk.Meta(meta)
			return res, nil
		}
	}
}

// toolNameOf returns the called tool's name for a log line, or "".
func toolNameOf(req mcpsdk.Request) string {
	if call, ok := req.(*mcpsdk.CallToolRequest); ok && call.Params != nil {
		return call.Params.Name
	}
	return ""
}

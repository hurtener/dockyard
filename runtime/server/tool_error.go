package server

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"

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

// handlerEntryKey carries a per-call *atomic.Bool that a Dockyard tool
// adapter sets when the SDK hands it decoded arguments.
type handlerEntryKey struct{}

// markHandlerEntered records that the SDK accepted this call's arguments and
// invoked the Dockyard adapter. It is a no-op outside a tools/call that went
// through toolErrorClassMiddleware.
func markHandlerEntered(ctx context.Context) {
	if entered, ok := ctx.Value(handlerEntryKey{}).(*atomic.Bool); ok {
		entered.Store(true)
	}
}

// toolErrorClassMiddleware adds `_meta.harbor.error` to a tools/call error
// result whose handler error reports a valid [ErrorClass]. It must run inside
// every middleware that re-encodes results, so it sees the SDK's
// *CallToolResult: the SDK keeps the handler's error on that result
// (GetError), which is how the class survives the SDK flattening the error to
// text content.
//
// An error result the SDK produced before any Dockyard adapter ran is an
// argument rejection: the SDK returns an error result before the handler
// only when the arguments fail the input schema or do not decode. Such a
// result is classified invalid_argument from that structural fact, never
// from its text.
//
// A panic, an unclassified handler error, or an unknown class leaves the
// result untouched: an absent classification is honest, a guessed one is
// not.
func toolErrorClassMiddleware(log *slog.Logger) mcpsdk.Middleware {
	return func(next mcpsdk.MethodHandler) mcpsdk.MethodHandler {
		return func(ctx context.Context, method string, req mcpsdk.Request) (mcpsdk.Result, error) {
			if method != "tools/call" {
				return next(ctx, method, req)
			}
			entered := new(atomic.Bool)
			ctx = context.WithValue(ctx, handlerEntryKey{}, entered)
			result, err := next(ctx, method, req)
			if err != nil {
				return result, err
			}
			res, ok := result.(*mcpsdk.CallToolResult)
			if !ok || res == nil || !res.IsError || res.GetError() == nil {
				return result, nil
			}
			var class ErrorClass
			var classified ClassifiedError
			switch {
			case errors.As(res.GetError(), &classified):
				class = ErrorClass(classified.ErrorClass())
			case !entered.Load():
				class = ErrorClassInvalidArgument
			default:
				return result, nil
			}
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

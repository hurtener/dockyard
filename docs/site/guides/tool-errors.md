# Tool errors

When a tool handler returns an error, Dockyard sends the host an MCP tool error:
a `CallToolResult` with `isError: true` and the error text as its content. The
model reads the text and can try something else.

A host that retries failed calls cannot tell from the text alone whether
calling again could work. A request that was throttled may succeed a second
later; a document that does not exist will not appear. Give the error a
**class** and the host can tell the two apart.

## Classify an error

Wrap any error with `server.ClassifyError`:

```go
import "github.com/hurtener/dockyard/runtime/server"

if resp.StatusCode == http.StatusNotFound {
	return tool.Result[contracts.ReadOutput]{}, server.ClassifyError(
		fmt.Errorf("not_found: document %s does not exist", in.DocumentID),
		server.ErrorClassNotFound)
}
```

Or let your own error type report its class. The method returns a plain
string, so the type does not need to import Dockyard:

```go
type APIError struct {
	Code    string
	Message string
}

func (e *APIError) Error() string { return e.Code + ": " + e.Message }

func (e *APIError) ErrorClass() string {
	switch e.Code {
	case "not_found":
		return "not_found"
	case "rate_limited":
		return "transient"
	default:
		return "" // no class: sent as before
	}
}
```

The class is found anywhere in the error chain, so
`fmt.Errorf("reading the sheet: %w", err)` keeps it. Argument errors from the
tool builder already report `invalid_argument`.

## The classes

| Class                  | Meaning                                                    | Calling again unchanged |
| ---------------------- | ---------------------------------------------------------- | ----------------------- |
| `invalid_argument`     | The arguments are wrong.                                   | Fails again             |
| `validation`           | The request breaks a domain rule.                          | Fails again             |
| `not_found`            | The target does not exist.                                 | Fails again             |
| `conflict`             | The target's current state rejects the call.               | Fails until it changes  |
| `tool_domain`          | Any other refusal by the tool's own rules.                 | Fails again             |
| `authorization`        | Missing permission, scope or consent.                      | Works after a grant     |
| `transient`            | Throttled, timed out, or briefly unavailable.              | May work                |
| `provider_unavailable` | The service behind the tool is down.                       | May work later          |

Any other value is logged as a warning and the error is sent without a class.

## On the wire

The content does not change. The result's `_meta` gains the class and the same
message:

```json
{
  "isError": true,
  "content": [{ "type": "text", "text": "not_found: document 42 does not exist" }],
  "_meta": {
    "harbor": {
      "error": { "class": "not_found", "message": "not_found: document 42 does not exist" }
    }
  }
}
```

[Harbor](https://github.com/hurtener/Harbor) reads `_meta.harbor.error` to
decide whether a failed call is worth retrying: a `not_found` call is not
retried, a `transient` one is. Hosts that do not know the key ignore it. See
decision D-207.

## Not classified

- An error without a class, and a handler panic, are sent exactly as before.
- Arguments the MCP SDK rejects against the input schema, before your handler
  runs, are sent without a class.
- A task-augmented call that fails becomes a failed task; `tasks/result`
  returns a JSON-RPC error, which carries no class.

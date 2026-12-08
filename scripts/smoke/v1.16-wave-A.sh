#!/usr/bin/env bash
# Smoke script for v1.16 wave A — a handler error can carry its error class.
# Decision: docs/decisions.md D-207 (no separate plan; RFC §6.3 note).
# A check against an unbuilt surface should skip(), not fail() — see common.sh.
set -uo pipefail
cd "$(dirname "$0")/../.."
. scripts/smoke/common.sh

echo "smoke: v1.16-wave-A tool-error-class"

# --- Item 1: the public classification API exists ----------------------------
if grep -q "type ErrorClass string" runtime/server/tool_error.go 2>/dev/null &&
   grep -q "type ClassifiedError interface" runtime/server/tool_error.go 2>/dev/null &&
   grep -q "func ClassifyError(" runtime/server/tool_error.go 2>/dev/null; then
  ok "server.ErrorClass / ClassifiedError / ClassifyError exist"
else
  fail "the tool-error classification API is missing"
fi

# --- Item 2: the middleware is wired innermost --------------------------------
if grep -q "AddReceivingMiddleware(toolErrorClassMiddleware(" runtime/server/server.go 2>/dev/null &&
   [ "$(grep -n 'AddReceivingMiddleware' runtime/server/server.go | head -1 | grep -c toolErrorClassMiddleware)" = "1" ]; then
  ok "toolErrorClassMiddleware is registered first (innermost)"
else
  fail "toolErrorClassMiddleware is not registered first in server.New"
fi

# --- Item 2b: every tool adapter marks entry (SDK rejections are classified) -
if [ "$(grep -c 'markHandlerEntered(ctx)' runtime/server/tool.go 2>/dev/null)" -ge 2 ] &&
   [ "$(grep -c 'markHandlerEntered(ctx)' runtime/server/content_tool.go 2>/dev/null)" -ge 1 ]; then
  ok "every tool adapter marks the call entered"
else
  fail "a tool adapter does not call markHandlerEntered; its errors would read as argument rejections"
fi

# --- Item 3: the wire shape lives only in protocolcodec (P3) ------------------
if grep -q "func EncodeToolErrorClassification" internal/protocolcodec/tool_error.go 2>/dev/null &&
   ! grep -rqs --include='*.go' --exclude='*_test.go' '"harbor"' runtime/ 2>/dev/null; then
  ok "_meta.harbor.error is encoded only in internal/protocolcodec"
else
  fail "the _meta.harbor key is missing from protocolcodec or leaked into runtime/"
fi

# --- Item 4: builder argument errors report invalid_argument ------------------
if grep -q "func (e \*ArgumentError) ErrorClass() string" runtime/tool/runtime.go 2>/dev/null; then
  ok "tool.ArgumentError reports an error class"
else
  fail "tool.ArgumentError does not report an error class"
fi

# --- Item 5: the invariants are asserted by tests ----------------------------
if grep -qs "TestToolError_ClassOnTheWire" runtime/server/tool_error_test.go &&
   grep -qs "TestToolError_ClassSurvivesModernLifecycle" runtime/server/tool_error_test.go &&
   grep -qs "TestToolError_ConcurrentCallsKeepTheirOwnClass" runtime/server/tool_error_test.go &&
   grep -qs "TestToolError_SDKArgumentRejectionIsInvalidArgument" runtime/server/tool_error_test.go &&
   grep -qs "TestInvalidArgumentsAreClassifiedOnTheWire" runtime/tool/argument_error_class_test.go &&
   grep -qs "TestToolErrorClassification_RoundTrip" internal/protocolcodec/tool_error_test.go &&
   grep -qs "TestArgumentErrorIsClassifiedInvalidArgument" runtime/tool/argument_error_class_test.go; then
  ok "wire, lifecycle, concurrency, codec, SDK-rejection and argument-error tests exist"
else
  fail "tool-error classification tests missing"
fi

# --- Item 6: decision, guide and skill are recorded --------------------------
if grep -qs "^## D-207" docs/decisions.md &&
   [ -f docs/site/guides/tool-errors.md ] &&
   grep -qs "ClassifyError" skills/add-a-tool/SKILL.md &&
   grep -qs "/guides/tool-errors" docs/site/.vitepress/config.ts; then
  ok "D-207, the tool-errors guide + nav, and the add-a-tool skill are recorded"
else
  fail "D-207, the tool-errors guide, its nav entry, or the skill update missing"
fi

smoke_summary

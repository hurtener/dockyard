#!/usr/bin/env bash
# Smoke script for v1.16 wave A — view-less tool visibility (.Visibility).
# Decision: docs/decisions.md D-207.
# A check against an unbuilt surface should skip(), not fail() — see common.sh.
set -uo pipefail
cd "$(dirname "$0")/../.."
. scripts/smoke/common.sh

echo "smoke: v1.16-wave-A view-less tool visibility"

# --- Item 1: the builder option exists on both builders -----------------------
if grep -q "func (b \*Builder\[In, Out\]) Visibility(visibility \.\.\.string)" runtime/tool/builder.go 2>/dev/null &&
   grep -q "func (b \*ContentBuilder\[In, Out\]) Visibility(visibility \.\.\.string)" runtime/tool/content.go 2>/dev/null; then
  ok "Builder.Visibility + ContentBuilder.Visibility exist"
else
  fail "Builder.Visibility or ContentBuilder.Visibility missing"
fi

# --- Item 2: the apps-layer encoder exists and goes through protocolcodec ----
if grep -q "func ToolVisibilityMeta(visibility \.\.\.string)" runtime/apps/apps.go 2>/dev/null &&
   grep -A30 "func ToolVisibilityMeta" runtime/apps/apps.go | grep -q "EncodeAppsToolMeta"; then
  ok "apps.ToolVisibilityMeta encodes through internal/protocolcodec"
else
  fail "apps.ToolVisibilityMeta missing or bypasses protocolcodec"
fi

# --- Item 3: the invariants are asserted by tests ----------------------------
if grep -qs "TestBuilderVisibility_WireShape" runtime/tool/visibility_test.go &&
   grep -qs "TestBuilderVisibility_AppCallableRoundTrip" runtime/tool/visibility_test.go &&
   grep -qs "TestBuilderVisibility_RejectsMisuse" runtime/tool/visibility_test.go &&
   grep -qs "TestToolVisibilityMeta" runtime/apps/apps_test.go &&
   grep -qs "TestGolden_AppsToolMetaVisibilityOnly" internal/protocolcodec/golden_test.go; then
  ok "wire-shape, round-trip, mutual-exclusion, apps and codec golden tests exist"
else
  fail "view-less visibility invariant tests missing"
fi

# --- Item 4: the tests pass ---------------------------------------------------
if command -v go >/dev/null 2>&1; then
  if go test -count=1 -run 'Visibility' ./runtime/tool/ ./runtime/apps/ ./internal/protocolcodec/ >/dev/null 2>&1; then
    ok "view-less visibility tests pass"
  else
    fail "view-less visibility tests fail"
  fi
else
  skip "go not on PATH — test run skipped"
fi

# --- Item 5: decision, RFC, glossary, skill and docs are recorded -------------
if grep -qs "^## D-207" docs/decisions.md &&
   grep -q "view-less tool" RFC-001-Dockyard.md 2>/dev/null &&
   grep -q "^\*\*View-less tool\*\*" docs/glossary.md 2>/dev/null &&
   grep -q "Visibility(tool.VisibilityModel, tool.VisibilityApp)" skills/attach-a-ui-resource/SKILL.md 2>/dev/null &&
   grep -q "Visibility(" skills/add-a-tool/SKILL.md 2>/dev/null &&
   grep -q "Visibility(" docs/site/guides/ui-resources.md 2>/dev/null; then
  ok "D-207, RFC §7.1, glossary, skills and ui-resources guide document .Visibility"
else
  fail "D-207 / RFC / glossary / skill / guide documentation missing"
fi

smoke_summary

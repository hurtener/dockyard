#!/usr/bin/env bash
# Smoke script for v1.16 wave B — the dockyard:"nonempty" contract tag.
# Decision: docs/decisions.md D-208 (no separate plan; RFC §6.2 note).
# A check against an unbuilt surface should skip(), not fail() — see common.sh.
set -uo pipefail
cd "$(dirname "$0")/../.."
. scripts/smoke/common.sh

echo "smoke: v1.16-wave-B nonempty-tag"

# --- Item 1: the generator applies the tag on both generation paths ----------
if [ "$(grep -c 'applyDockyardTag(' internal/codegen/schema.go 2>/dev/null)" -ge 3 ]; then
  ok "applyDockyardTag is defined and applied on the inferred and recursive paths"
else
  fail "applyDockyardTag is missing or not applied on both generation paths"
fi

# --- Item 2: the golden fixture pins minLength -------------------------------
if grep -q '"minLength": 1' internal/codegen/testdata/nonempty_input.golden 2>/dev/null; then
  ok "nonempty_input.golden pins minLength: 1"
else
  fail "nonempty_input.golden is missing or carries no minLength"
fi

# --- Item 3: the invariants are asserted by tests ----------------------------
if grep -qs "TestNonEmpty_RejectsEmptyStrings" internal/codegen/nonempty_test.go &&
   grep -qs "TestDockyardTag_InvalidUseFailsLoudly" internal/codegen/nonempty_test.go &&
   grep -qs "TestNonEmpty_RecursiveContract" internal/codegen/nonempty_test.go &&
   grep -qs "TestNonEmptyFieldRejectedOnTheWire" runtime/tool/nonempty_test.go; then
  ok "validation, loud-failure, recursive-path and wire tests exist"
else
  fail "nonempty tag tests missing"
fi

# --- Item 4: decision, guide, skill and glossary are recorded ----------------
if grep -qs "^## D-208" docs/decisions.md &&
   grep -qs 'dockyard:"nonempty"' docs/site/guides/contracts.md &&
   grep -qs 'dockyard:"nonempty"' skills/define-contracts/SKILL.md &&
   grep -qs "nonempty. tag" docs/glossary.md; then
  ok "D-208, the contracts guide, the define-contracts skill and the glossary are recorded"
else
  fail "D-208, guide, skill or glossary entry for the nonempty tag missing"
fi

smoke_summary

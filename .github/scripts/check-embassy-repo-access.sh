#!/usr/bin/env bash
# F-STO-03: the federation aggregates (embassy_jobs, embassy_links) are only
# read and written through shared/pkg/embassydb (Jobs / Links stores, with the
# optimistic version check). This gate fails when Go code outside that package
# touches them through GORM or raw SQL.
#
# Rules (non-test .go files under services/, excluding embassydb, models and
# testutil):
#   1. a GORM call whose target is the model:  .Model(&models.EmbassyJob{}) …
#   2. a model variable that a GORM read/write fills or saves (within 8 lines):
#        var row models.EmbassyJob  …  .Take(&row) / .Save(&row) / .Create(&row)
#   3. raw SQL naming the tables: "… embassy_jobs …" inside a string literal
#      passed to Raw/Exec/Table.
# It is a text check, not a type check: a store helper with an unusual shape
# can slip through, so reviewers still look; it catches the usual pattern.
set -euo pipefail
cd "$(dirname "$0")/../.."

files=$(git ls-files 'services/*.go' | grep -v '_test\.go$' |
  grep -v -e '^services/shared/pkg/embassydb/' -e '^services/shared/pkg/models/' -e '^services/shared/testutil/' || true)
fail=0
for f in $files; do
  # Rule 1
  if grep -nE '\.(Model|Create|Save|Find|Take|First|Delete|Updates|Update)\(&?(models\.)?Embassy(Job|Link)(\{|\b)' "$f"; then
    echo "  ^ $f: direct GORM access to EmbassyJob/EmbassyLink (use embassydb.Jobs / embassydb.Links)"; fail=1
  fi
  # Rule 2: a variable declared with the model type and passed to GORM within
  # the next 8 lines (same function in practice).
  if awk '
    match($0, /var [A-Za-z_][A-Za-z0-9_]* \[?\]?models\.Embassy(Job|Link)([^A-Za-z0-9_]|$)/) {
      split(substr($0, RSTART), w, " "); v = w[2]; until = NR + 8; next
    }
    v != "" && NR <= until && index($0, "(&" v ")") && $0 ~ /\.(Take|First|Find|Save|Create|Delete|Scan)\(&/ {
      printf "%d:%s\n", NR, $0; hit = 1
    }
    END { exit hit ? 0 : 1 }' "$f"; then
    echo "  ^ $f: GORM fills/saves a models.EmbassyJob/EmbassyLink variable outside embassydb"; fail=1
  fi
  # Rule 3
  if grep -nE '(Raw|Exec|Table)\([^)]*embassy_(jobs|links)\b' "$f"; then
    echo "  ^ $f: raw SQL on embassy_jobs/embassy_links outside embassydb"; fail=1
  fi
done
if [ "$fail" -ne 0 ]; then
  echo "embassy repo-access gate: FAILED"; exit 1
fi
echo "embassy repo-access gate: ok ($(echo "$files" | wc -l) files)"

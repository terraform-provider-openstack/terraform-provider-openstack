#!/bin/bash
#
# Check that every acceptance test belongs to exactly one suite in
# scripts/acceptance-suites, and that every suite (except "no-ci" ones) is
# run by a functional workflow.

set -o pipefail

cd "$(dirname "$0")/.." || exit 1

SUITES_FILE=scripts/acceptance-suites
failed=

tests=$(go test ./openstack -list '^TestAcc' | grep '^TestAcc') || exit 1
suites=$(grep -vE '^\s*(#|$)' "${SUITES_FILE}")

# Every test must match exactly one suite.
while read -r test; do
  matches=$(while read -r name regex _; do
    grep -qE "${regex}" <<< "${test}" && echo "${name}"
  done <<< "${suites}" | paste -sd ' ')
  count=$(wc -w <<< "${matches}")
  if [[ ${count} -eq 0 ]]; then
    echo "${test} doesn't match any suite in ${SUITES_FILE}"
    failed=1
  elif [[ ${count} -gt 1 ]]; then
    echo "${test} matches more than one suite: ${matches}"
    failed=1
  fi
done <<< "${tests}"

# Every suite must be used by a workflow, unless it's marked no-ci.
used=$(sed -nE 's/^\s*ACCEPTANCE_SUITE: *"?([^"]*)"?\s*$/\1/p' .github/workflows/functional-*.yml | tr ' ' '\n')
while read -r name _ flags; do
  [[ ${flags} == *no-ci* ]] && continue
  if ! grep -qxF -- "${name}" <<< "${used}"; then
    echo "Suite ${name} isn't used by any .github/workflows/functional-*.yml"
    failed=1
  fi
done <<< "${suites}"

if [[ -n ${failed} ]]; then
  echo "Update ${SUITES_FILE} or the test names, see the comment at the top of that file."
  exit 1
fi

echo "All $(wc -l <<< "${tests}") acceptance tests belong to exactly one suite."

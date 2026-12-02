#!/bin/bash
#
set -x
set -o pipefail

# Check that every acceptance test is run by exactly one CI suite.
"$(dirname "$0")/check-suites.sh" || exit 1

# Run all unit tests
go test ./... -v -count=5 -run '^TestUnit'

#!/usr/bin/env bash

set -euo pipefail

# Ensure sqlc has generated code using go tool integration.
go tool sqlc generate

# Drop generic CRUD helpers we don't utilize to keep the tree tidy.
rm -f ./zz/crud_*.go

# Normalize formatting so diffs stay stable.
gofmt -w ./zz

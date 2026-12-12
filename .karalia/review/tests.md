# Test rules

## Table-driven tests

Tests with more than two cases are table-driven, with a `name` field per case.

Use `t.Run(tc.name, ...)` for each case.

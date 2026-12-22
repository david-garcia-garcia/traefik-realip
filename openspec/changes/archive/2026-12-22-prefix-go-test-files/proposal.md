# Proposal

## Why

Go test files are listed between the production files they test. A shared `zzz_` prefix groups them after the production files in an alphabetical listing.

## What Changes

- Rename `iplookup_test.go` to `zzz_iplookup_test.go`.
- Rename `plugin_test.go` to `zzz_plugin_test.go`.
- Rename `resolution_test.go` to `zzz_resolution_test.go`.

Out of scope: test function names, test contents, `Test-Integration.ps1`, and a CI check for the prefix.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. Plugin behavior does not change, so this change sets `skip_specs: true`.

## Impact

Three test files in the root package. No change to the plugin, its configuration, CI or dependencies.

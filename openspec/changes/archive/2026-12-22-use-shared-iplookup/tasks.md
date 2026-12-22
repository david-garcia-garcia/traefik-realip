# Tasks

## 1. Replace the lookup

- [x] 1.1 Add the dependency at v1.0.15 and vendor it, and verify that `go mod verify` and a `-mod=vendor` build pass
- [x] 1.2 Use `iplookup.Helper` in `plugin.go`, remove `iplookup.go` and its tests, and verify that no reference to the old helper remains
- [x] 1.3 Test family isolation, nested ranges, range edges and rejected entries through the plugin, and verify that `go test ./...` passes

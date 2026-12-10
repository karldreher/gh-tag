package cmd

import "runtime/debug"

// buildVersion returns the version the Go toolchain stamped into the binary.
// Since Go 1.24, `go build` derives it from the git tag or commit, so release
// builds need no -ldflags injection.
func buildVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestVersionVariables guards audit finding 1.2: the -X linker flags in
// the Makefile, build.sh and scripts/release.sh inject
// main.Version/main.Commit/main.BuildDate, so these variables must exist
// and carry a sane default when the binary is built without -ldflags.
func TestVersionVariables(t *testing.T) {
	if Version == "" {
		t.Fatal("Version must not be empty")
	}
	if matched, _ := regexp.MatchString(`^\d+\.\d+\.\d+$`, Version); !matched {
		t.Fatalf("Version %q is not a semver x.y.z string", Version)
	}
	if Commit == "" {
		t.Fatal("Commit must not be empty")
	}
	if BuildDate == "" {
		t.Fatal("BuildDate must not be empty")
	}
}

// TestBuildScriptsMainPackage guards audit finding 1.1: every build script
// must point at a package that actually exists in this repository.
// main.go lives in the repository root; there is no cmd/andtls.
func TestBuildScriptsMainPackage(t *testing.T) {
	cases := []struct {
		file    string
		pattern string
	}{
		{"Makefile", `^MAIN_PACKAGE=(.+)$`},
		{"build.sh", `^MAIN_PKG="(.+)"$`},
		{"scripts/release.sh", `^MAIN_PKG="(.+)"$`},
		{"scripts/dev.sh", `^exec go run (.+)$`},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			data, err := os.ReadFile(tc.file)
			if err != nil {
				t.Fatalf("cannot read %s: %v", tc.file, err)
			}
			re := regexp.MustCompile(`(?m)` + tc.pattern)
			m := re.FindSubmatch(data)
			if m == nil {
				t.Fatalf("%s: no main package reference found (pattern %s)", tc.file, tc.pattern)
			}
			pkgPath := strings.Trim(string(m[1]), `"'`)
			abs := filepath.Join(".", pkgPath)
			info, err := os.Stat(abs)
			if err != nil {
				t.Fatalf("%s: main package %q does not exist: %v", tc.file, pkgPath, err)
			}
			if !info.IsDir() {
				t.Fatalf("%s: main package %q is not a directory", tc.file, pkgPath)
			}
			if _, err := os.Stat(filepath.Join(abs, "main.go")); err != nil {
				t.Fatalf("%s: main package %q contains no main.go: %v", tc.file, pkgPath, err)
			}
		})
	}
}

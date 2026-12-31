//go:build darwin || linux || windows

package oomprofile

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

//go:noinline
func memoryProfileSample(size int) []byte {
	return make([]byte, size)
}

func TestMemoryProfiles(t *testing.T) {
	oldRate := runtime.MemProfileRate
	runtime.MemProfileRate = 1
	defer func() { runtime.MemProfileRate = oldRate }()
	sample := memoryProfileSample(1 << 16)
	defer runtime.KeepAlive(sample)
	runtime.GC()
	runtime.GC()
	for _, name := range []string{"heap", "allocs"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), name+".pb")
			if err := WriteFile(path, name); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command("go", "tool", "pprof", "-top", "-nodefraction=0", "-nodecount=0", path).CombinedOutput()
			if err != nil || !strings.Contains(string(out), "memoryProfileSample") {
				t.Fatalf("reading %s profile: %v\n%s", name, err, out)
			}
		})
	}
}

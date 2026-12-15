package debugger_test

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/aileron-projects/go-debugger"
	"github.com/aileron-projects/go-tester"
)

// TestPackagesEnv checks that GO_DEBUGGER_DUMP_PACKAGES and
// GO_DEBUGGER_DUMPERR_PACKAGES filter only their own dumps.
// The environment variables are read in init, so the checks run in a subprocess.
func TestPackagesEnv(t *testing.T) {
	if os.Getenv("GO_DEBUGGER_TEST_SUBPROCESS") == "1" {
		var buf bytes.Buffer
		debugger.DumpAlwaysTo(&buf, "dump")
		debugger.DumpErrAlwaysTo(&buf, "dumperr", os.ErrNotExist)
		_, _ = os.Stdout.WriteString(buf.String())
		return
	}
	testCases := map[string]struct {
		env         string
		wantDump    bool
		wantDumpErr bool
	}{
		"no filter":            {env: "", wantDump: true, wantDumpErr: true},
		"filter dump":          {env: "GO_DEBUGGER_DUMP_PACKAGES=other", wantDump: false, wantDumpErr: true},
		"filter dumperr":       {env: "GO_DEBUGGER_DUMPERR_PACKAGES=other", wantDump: true, wantDumpErr: false},
		"dumperr matches self": {env: "GO_DEBUGGER_DUMPERR_PACKAGES=github.com/aileron-projects/go-debugger_test", wantDump: true, wantDumpErr: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestPackagesEnv$")
			cmd.Env = append(os.Environ(), "GO_DEBUGGER_TEST_SUBPROCESS=1", tc.env)
			out, err := cmd.Output()
			tester.AssertEqual(t, nil, err)
			result := string(out)
			tester.AssertEqual(t, tc.wantDump, strings.Contains(result, "[DEBUGGER][DUMP] dump"))
			tester.AssertEqual(t, tc.wantDumpErr, strings.Contains(result, "[DEBUGGER][DUMPERR] dumperr"))
		})
	}
}

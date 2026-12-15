package debugger

import (
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/davecgh/go-spew/spew"
)

var (
	// muDump protects dumpTo and dumpPkg.
	muDump = sync.Mutex{}
	// dumpTo is the output destination of object dumps.
	// It is set by the "GO_DEBUGGER_DUMP_OUTPUT" environment variable.
	dumpTo io.Writer = os.Stdout
	// dumpPkg is the list of package import paths whose object dumps are output.
	// If empty, dumps from all packages are output.
	// It is set by the "GO_DEBUGGER_DUMP_PACKAGES" environment variable.
	dumpPkg []string = nil
	// DumpConfig is the format configuration of object dumps.
	// See [spew.ConfigState].
	DumpConfig = spew.ConfigState{
		Indent:                  " ",
		DisablePointerAddresses: true,
		DisableCapacities:       true,
		SortKeys:                true,
	}
)

func init() {
	dumpTo = getWriter(os.Getenv("GO_DEBUGGER_DUMP_OUTPUT"), "go-dump-*.log")
	for s := range strings.SplitSeq(os.Getenv("GO_DEBUGGER_DUMP_PACKAGES"), ",") {
		if dp := strings.TrimSpace(s); dp != "" {
			dumpPkg = append(dumpPkg, dp)
		}
	}
}

// Dump prints dumps of the objects a with the message msg.
// It does nothing unless built with the "dump" tag.
func Dump(msg string, a ...any) {
	if dumpEnabled {
		muDump.Lock()
		defer muDump.Unlock()
		dump(dumpTo, msg, a...)
	}
}

// DumpTo prints dumps of the objects a with the message msg to w.
// It does nothing unless built with the "dump" tag.
// Unlike [Dump], it does not lock w, so the caller must synchronize
// concurrent writes to w.
func DumpTo(w io.Writer, msg string, a ...any) {
	if dumpEnabled {
		dump(w, msg, a...)
	}
}

// DumpAlways prints dumps of the objects a with the message msg.
// Unlike [Dump], it does not require the "dump" build tag.
func DumpAlways(msg string, a ...any) {
	muDump.Lock()
	defer muDump.Unlock()
	dump(dumpTo, msg, a...)
}

// DumpAlwaysTo prints dumps of the objects a with the message msg to w.
// Unlike [DumpTo], it does not require the "dump" build tag.
// It does not lock w, so the caller must synchronize concurrent writes to w.
func DumpAlwaysTo(w io.Writer, msg string, a ...any) {
	dump(w, msg, a...)
}

func dump(w io.Writer, msg string, a ...any) {
	loc := FrameLocation(CallerFrame(2))
	if len(dumpPkg) > 0 && !slices.Contains(dumpPkg, loc.Pkg) {
		return
	}

	_, _ = w.Write([]byte(time.Now().Format(time.DateTime) + " [DEBUGGER][DUMP] " + msg + "\n"))
	_, _ = w.Write([]byte("  | Caller: " + loc.String() + "\n"))

	pw := &prefixWriter{
		w:       w,
		newline: true,
		prefix:  []byte("  | "),
	}
	dc := &DumpConfig
	for i := range a {
		_, _ = pw.Write([]byte("┌── args[" + strconv.Itoa(i) + "]\n"))
		dc.Fdump(pw, a[i])
	}
}

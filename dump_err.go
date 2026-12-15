package debugger

import (
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/davecgh/go-spew/spew"
)

var (
	// muDumpErr protects dumpErrTo.
	muDumpErr = sync.Mutex{}
	// dumpErrTo is the output destination of error dumps.
	// It is set by the "GO_DEBUGGER_DUMPERR_OUTPUT" environment variable.
	dumpErrTo io.Writer = os.Stdout
	// dumpErrPkg is the list of package import paths whose error dumps are output.
	// If empty, dumps from all packages are output.
	// It is set by the "GO_DEBUGGER_DUMPERR_PACKAGES" environment variable.
	dumpErrPkg []string = nil
	// DumpErrConfig is the format configuration of error dumps.
	// See [spew.ConfigState].
	DumpErrConfig = spew.ConfigState{
		Indent:                  " ",
		DisablePointerAddresses: true,
		DisableCapacities:       true,
		SortKeys:                true,
	}
)

func init() {
	dumpErrTo = getWriter(os.Getenv("GO_DEBUGGER_DUMPERR_OUTPUT"), "go-dumperr-*.log")
	for s := range strings.SplitSeq(os.Getenv("GO_DEBUGGER_DUMPERR_PACKAGES"), ",") {
		if dp := strings.TrimSpace(s); dp != "" {
			dumpErrPkg = append(dumpErrPkg, dp)
		}
	}
}

// DumpErr prints dumps of the errors errs and the stack trace with the message msg.
// It does nothing unless built with the "dumperr" tag.
// It prints nothing when errs is empty.
func DumpErr(msg string, errs ...error) {
	if dumpErrEnabled {
		muDumpErr.Lock()
		defer muDumpErr.Unlock()
		dumpErr(dumpErrTo, msg, errs...)
	}
}

// DumpErrTo prints dumps of the errors errs and the stack trace with the message msg to w.
// It does nothing unless built with the "dumperr" tag.
// Unlike [DumpErr], it does not lock w, so the caller must synchronize
// concurrent writes to w.
func DumpErrTo(w io.Writer, msg string, errs ...error) {
	if dumpErrEnabled {
		dumpErr(w, msg, errs...)
	}
}

// DumpErrAlways prints dumps of the errors errs and the stack trace with the message msg.
// Unlike [DumpErr], it does not require the "dumperr" build tag.
func DumpErrAlways(msg string, errs ...error) {
	muDumpErr.Lock()
	defer muDumpErr.Unlock()
	dumpErr(dumpErrTo, msg, errs...)
}

// DumpErrAlwaysTo prints dumps of the errors errs and the stack trace with the message msg to w.
// Unlike [DumpErrTo], it does not require the "dumperr" build tag.
// It does not lock w, so the caller must synchronize concurrent writes to w.
func DumpErrAlwaysTo(w io.Writer, msg string, errs ...error) {
	dumpErr(w, msg, errs...)
}

func dumpErr(w io.Writer, msg string, errs ...error) {
	if len(errs) == 0 {
		return
	}

	loc := FrameLocation(CallerFrame(2))
	if len(dumpErrPkg) > 0 && !slices.Contains(dumpErrPkg, loc.Pkg) {
		return
	}

	stack := make([]byte, 1<<14) // Read at most 16 KiB.
	n := runtime.Stack(stack, false)

	_, _ = w.Write([]byte(time.Now().Format(time.DateTime) + " [DEBUGGER][DUMPERR] " + msg + "\n"))
	_, _ = w.Write([]byte("  | Caller: " + loc.String() + "\n"))

	pw := &prefixWriter{
		w:       w,
		newline: true,
		prefix:  []byte("  | "),
	}
	dc := &DumpErrConfig
	for _, err := range errs {
		if err == nil {
			_, _ = pw.Write([]byte("┌── Error: <nil>\n"))
			continue
		}
		_, _ = pw.Write([]byte("┌── Error: " + err.Error() + "\n"))
		dc.Fdump(pw, err)
	}
	_, _ = pw.Write([]byte("┌── Stack Trace:\n"))
	_, _ = pw.Write(stack[:n])
}

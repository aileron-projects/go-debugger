package debugger

import (
	"net/url"
	"runtime"
	"strconv"
	"strings"
)

// Location is the source location of a stack frame.
// See also [runtime.Frame].
type Location struct {
	// Pkg is the package import path (e.g. "github.com/foo/bar").
	// It is "main" for the main package.
	Pkg string `json:"pkg" msgpack:"pkg" xml:"pkg" yaml:"pkg"`
	// File is the source file path as reported by the runtime.
	// It is an absolute path unless built with "-trimpath".
	File string `json:"file" msgpack:"file" xml:"file" yaml:"file"`
	// Func is the function name without the package path.
	// Methods and closures are included, e.g. "(*T).Method" or "main.func1".
	Func string `json:"func" msgpack:"func" xml:"func" yaml:"func"`
	// Line is the line number.
	Line int `json:"line" msgpack:"line" xml:"line" yaml:"line"`
}

// String returns the location in the form
// "Pkg:<pkg> Func:<func> File:<file>:<line>".
// The "<file>:<line>" form can be opened directly by most IDEs and editors.
func (l *Location) String() string {
	var builder strings.Builder
	builder.Grow(80)
	builder.WriteString("Pkg:")
	builder.WriteString(l.Pkg)
	builder.WriteString(" Func:")
	builder.WriteString(l.Func)
	builder.WriteString(" File:")
	builder.WriteString(l.File)
	builder.WriteByte(':')
	builder.WriteString(strconv.Itoa(l.Line))
	return builder.String()
}

// FrameLocation converts [runtime.Frame] to [Location].
// It returns the zero value of [Location] when f is the zero value of [runtime.Frame].
func FrameLocation(f runtime.Frame) Location {
	if f.PC == 0 {
		return Location{}
	}
	// f.Function is "<Pkg>.<Func>". The package path cannot contain '.'
	// after the last '/' because the runtime escapes it as "%2e"
	// (e.g. "gopkg.in/yaml%2ev3.Marshal"), so the first '.' after
	// the last '/' separates the package path and the function name.
	pkg, fn := "", f.Function
	slash := max(0, strings.LastIndexByte(fn, '/'))
	if dot := strings.IndexByte(fn[slash:], '.'); dot >= 0 {
		pkg, fn = fn[:slash+dot], fn[slash+dot+1:]
		// The escape format is the same as URL percent-encoding.
		if p, err := url.PathUnescape(pkg); err == nil {
			pkg = p
		}
	}
	return Location{
		Pkg:  pkg,
		File: f.File,
		Line: f.Line,
		Func: fn,
	}
}

// FramesLocations converts each [runtime.Frame] in fs to [Location].
func FramesLocations(fs []runtime.Frame) []Location {
	frames := make([]Location, len(fs))
	for i := range fs {
		frames[i] = FrameLocation(fs[i])
	}
	return frames
}

// CallerFrame returns a single caller frame.
// skip is the number of stack frames to skip.
// skip=0 means the caller of CallerFrame, and skip=1 means the caller of that caller.
// It returns the zero value of [runtime.Frame] when there is no frame to report.
// See also [runtime.Caller].
func CallerFrame(skip int) runtime.Frame {
	pc := make([]uintptr, 1)
	n := runtime.Callers(skip+2, pc)
	if n < 1 {
		return runtime.Frame{} // No frame to report.
	}
	frame, _ := runtime.CallersFrames(pc).Next()
	return frame
}

// CallerFrames returns the caller frames, starting from the innermost one.
// skip is the number of stack frames to skip.
// skip=0 starts from the caller of CallerFrames, and skip=1 starts from the caller of that caller.
// It returns nil when there is no frame to report.
// It returns at most 64 frames.
// See also [runtime.CallersFrames].
func CallerFrames(skip int) []runtime.Frame {
	pcs := make([]uintptr, 64) // Max 64 frames.
	n := runtime.Callers(skip+2, pcs)
	if n < 1 {
		return nil // No frames to report.
	}
	frames := runtime.CallersFrames(pcs[:n])
	fs := make([]runtime.Frame, n)
	for i := range n {
		fs[i], _ = frames.Next()
	}
	return fs
}

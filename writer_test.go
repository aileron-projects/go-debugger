package debugger

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/aileron-projects/go-tester"
)

func TestGetWriter(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		w := getWriter("", "")
		tester.AssertEqual(t, io.Writer(os.Stdout), w)
	})
	t.Run("stdout", func(t *testing.T) {
		w := getWriter("Stdout", "")
		tester.AssertEqual(t, io.Writer(os.Stdout), w)
	})
	t.Run("stderr", func(t *testing.T) {
		w := getWriter("Stderr", "")
		tester.AssertEqual(t, io.Writer(os.Stderr), w)
	})
	t.Run("discard", func(t *testing.T) {
		w := getWriter("Discard", "")
		tester.AssertEqual(t, io.Writer(io.Discard), w)
	})
	t.Run("discard", func(t *testing.T) {
		w := getWriter("Discard", "")
		tester.AssertEqual(t, io.Writer(io.Discard), w)
	})
	t.Run("file", func(t *testing.T) {
		var dir, pattern string
		f := &os.File{}
		createTemp = func(d, p string) (*os.File, error) {
			dir = d
			pattern = p
			return f, nil
		}
		w := getWriter("File", "test-*.log")
		tester.AssertEqual(t, io.Writer(f), w)
		tester.AssertEqual(t, "", dir)
		tester.AssertEqual(t, "test-*.log", pattern)
	})
	t.Run("file panic", func(t *testing.T) {
		defer func() {
			r := recover()
			tester.AssertEqual(t, true, r != nil)
		}()
		createTemp = func(_, _ string) (*os.File, error) {
			return nil, os.ErrPermission
		}
		w := getWriter("File", "test-*.log")
		tester.AssertEqual(t, nil, w) // This wont't be run.
	})
	t.Run("unknown panic", func(t *testing.T) {
		defer func() {
			r := recover()
			tester.AssertEqual(t, true, r != nil)
		}()
		w := getWriter("unknown", "")
		tester.AssertEqual(t, nil, w) // This wont't be run.
	})
}

func TestPrefixWriter(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		newline bool
		inputs  []string
		want    string
	}{
		"single line":         {newline: true, inputs: []string{"a\n"}, want: "> a\n"},
		"multiple lines":      {newline: true, inputs: []string{"a\nb\n"}, want: "> a\n> b\n"},
		"no trailing newline": {newline: true, inputs: []string{"a\nb"}, want: "> a\n> b"},
		"split line":          {newline: true, inputs: []string{"a", "b\n", "c\n"}, want: "> ab\n> c\n"},
		"empty line":          {newline: true, inputs: []string{"\n\n"}, want: "> \n> \n"},
		"empty input":         {newline: true, inputs: []string{""}, want: ""},
		"not at line start":   {newline: false, inputs: []string{"a\nb\n"}, want: "a\n> b\n"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			pw := &prefixWriter{w: &buf, newline: tc.newline, prefix: []byte("> ")}
			for _, in := range tc.inputs {
				n, err := pw.Write([]byte(in))
				tester.AssertEqual(t, nil, err)
				tester.AssertEqual(t, len(in), n) // The prefix is not counted.
			}
			tester.AssertEqual(t, tc.want, buf.String())
		})
	}
}

// errWriter fails after writing limit bytes.
type errWriter struct {
	buf   bytes.Buffer
	limit int
	short bool // If true, return a short write without an error.
}

var errTest = errors.New("test error")

func (w *errWriter) Write(p []byte) (int, error) {
	if w.buf.Len()+len(p) <= w.limit {
		return w.buf.Write(p)
	}
	n := w.limit - w.buf.Len()
	w.buf.Write(p[:n])
	if w.short {
		return n, nil
	}
	return n, errTest
}

func TestPrefixWriterError(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		limit   int
		short   bool
		wantN   int
		wantErr error
	}{
		"error on first prefix":  {limit: 0, wantN: 0, wantErr: errTest},
		"error in first line":    {limit: 3, wantN: 1, wantErr: errTest},
		"error on second prefix": {limit: 5, wantN: 2, wantErr: errTest},
		"error in second line":   {limit: 7, wantN: 3, wantErr: errTest},
		"short write":            {limit: 3, short: true, wantN: 1, wantErr: io.ErrShortWrite},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Writes "> a\n> b\n" (8 bytes) in total for the input "a\nb\n" (4 bytes).
			w := &errWriter{limit: tc.limit, short: tc.short}
			pw := &prefixWriter{w: w, newline: true, prefix: []byte("> ")}
			n, err := pw.Write([]byte("a\nb\n"))
			tester.AssertEqual(t, tc.wantN, n)
			tester.AssertEqual(t, true, errors.Is(err, tc.wantErr))
		})
	}
}

package debugger

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

var (
	// createTemp creates a temporary file.
	// It is a variable so that tests can replace it.
	createTemp = os.CreateTemp
)

// getWriter returns the output destination specified by writeTo.
// writeTo is case-insensitive and takes one of the following values:
//   - "" or "stdout": Standard output.
//   - "stderr": Standard error output.
//   - "discard": Discard all output.
//   - "file": A new temporary file whose name follows the pattern.
//     See [os.CreateTemp] for the pattern format.
//
// It panics when writeTo is an unknown value or the file cannot be created.
func getWriter(writeTo string, pattern string) io.Writer {
	switch strings.ToLower(writeTo) {
	case "", "stdout":
		return os.Stdout
	case "stderr":
		return os.Stderr
	case "discard":
		return io.Discard
	case "file":
		f, err := createTemp("", pattern)
		if err != nil {
			err = fmt.Errorf("go-debugger/debugger: creating dump file failed [%w]", err)
			panic(err)
		}
		return f
	default:
		err := fmt.Errorf("go-debugger/debugger: unknown dump target `%s`", writeTo)
		panic(err)
	}
}

// prefixWriter writes p to w, adding prefix at the start of each line.
// newline reports whether the next write starts a new line.
type prefixWriter struct {
	w       io.Writer
	newline bool
	prefix  []byte
}

// Write writes p to the underlying writer with the prefix.
// The returned n is the number of bytes written from p, not including the prefix,
// as required by [io.Writer]. It stops at the first error of the underlying writer.
func (pw *prefixWriter) Write(p []byte) (n int, err error) {
	for len(p) > 0 {
		if pw.newline {
			if _, err := pw.w.Write(pw.prefix); err != nil {
				return n, err
			}
			pw.newline = false
		}
		line := p
		if i := bytes.IndexByte(p, '\n'); i >= 0 {
			line = p[:i+1]
		}
		nn, err := pw.w.Write(line)
		n += nn
		if err != nil {
			return n, err
		}
		if nn < len(line) {
			return n, io.ErrShortWrite
		}
		pw.newline = line[len(line)-1] == '\n'
		p = p[len(line):]
	}
	return n, nil
}

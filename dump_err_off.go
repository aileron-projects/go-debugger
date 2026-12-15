//go:build !dumperr

package debugger

// dumpErrEnabled reports whether error dumps are enabled.
// Build with "-tags dumperr" to enable them.
const dumpErrEnabled = false

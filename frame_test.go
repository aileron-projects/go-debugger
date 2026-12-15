package debugger_test

import (
	"runtime"
	"strings"
	"testing"

	"github.com/aileron-projects/go-debugger"
	"github.com/aileron-projects/go-tester"
)

func TestFrameLocation(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		frame runtime.Frame
		want  debugger.Location
		str   string
	}{
		"empty frame": {
			frame: runtime.Frame{},
			want:  debugger.Location{},
			str:   "Pkg: Func: File::0",
		},
		"non empty frame": {
			frame: runtime.Frame{PC: 123, Function: "foo/bar.testFunc", File: "foo/bar/test.go", Line: 100},
			want:  debugger.Location{Pkg: "foo/bar", File: "foo/bar/test.go", Func: "testFunc", Line: 100},
			str:   "Pkg:foo/bar Func:testFunc File:foo/bar/test.go:100",
		},
		"inline func": {
			frame: runtime.Frame{PC: 123, Function: "foo/bar.testFunc.func1", File: "foo/bar/test.go", Line: 100},
			want:  debugger.Location{Pkg: "foo/bar", File: "foo/bar/test.go", Func: "testFunc.func1", Line: 100},
			str:   "Pkg:foo/bar Func:testFunc.func1 File:foo/bar/test.go:100",
		},
		"short func name": {
			frame: runtime.Frame{PC: 123, Function: "bar.testFunc", File: "test.go", Line: 100},
			want:  debugger.Location{Pkg: "bar", File: "test.go", Func: "testFunc", Line: 100},
			str:   "Pkg:bar Func:testFunc File:test.go:100",
		},
		"absolute file path": {
			frame: runtime.Frame{PC: 123, Function: "foo/bar.testFunc", File: "/home/user/src/bar/test.go", Line: 100},
			want:  debugger.Location{Pkg: "foo/bar", File: "/home/user/src/bar/test.go", Func: "testFunc", Line: 100},
			str:   "Pkg:foo/bar Func:testFunc File:/home/user/src/bar/test.go:100",
		},
		"main package": {
			frame: runtime.Frame{PC: 123, Function: "main.main", File: "/home/user/src/app/main.go", Line: 100},
			want:  debugger.Location{Pkg: "main", File: "/home/user/src/app/main.go", Func: "main", Line: 100},
			str:   "Pkg:main Func:main File:/home/user/src/app/main.go:100",
		},
		"dot in last path element": {
			frame: runtime.Frame{PC: 123, Function: "gopkg.in/yaml%2ev3.Marshal", File: "/go/pkg/mod/gopkg.in/yaml.v3@v3.0.1/yaml.go", Line: 100},
			want:  debugger.Location{Pkg: "gopkg.in/yaml.v3", File: "/go/pkg/mod/gopkg.in/yaml.v3@v3.0.1/yaml.go", Func: "Marshal", Line: 100},
			str:   "Pkg:gopkg.in/yaml.v3 Func:Marshal File:/go/pkg/mod/gopkg.in/yaml.v3@v3.0.1/yaml.go:100",
		},
		"module cache path": {
			frame: runtime.Frame{PC: 123, Function: "github.com/davecgh/go-spew/spew.handleMethods", File: "/home/user/go/pkg/mod/github.com/davecgh/go-spew@v1.1.1/spew/common.go", Line: 100},
			want:  debugger.Location{Pkg: "github.com/davecgh/go-spew/spew", File: "/home/user/go/pkg/mod/github.com/davecgh/go-spew@v1.1.1/spew/common.go", Func: "handleMethods", Line: 100},
			str:   "Pkg:github.com/davecgh/go-spew/spew Func:handleMethods File:/home/user/go/pkg/mod/github.com/davecgh/go-spew@v1.1.1/spew/common.go:100",
		},
		"method": {
			frame: runtime.Frame{PC: 123, Function: "example.com/x/foo%2ev2.(*T).M", File: "/src/foo.v2/foo.go", Line: 100},
			want:  debugger.Location{Pkg: "example.com/x/foo.v2", File: "/src/foo.v2/foo.go", Func: "(*T).M", Line: 100},
			str:   "Pkg:example.com/x/foo.v2 Func:(*T).M File:/src/foo.v2/foo.go:100",
		},
		"generic func": {
			frame: runtime.Frame{PC: 123, Function: "foo/bar.Gen[...]", File: "/src/bar/gen.go", Line: 100},
			want:  debugger.Location{Pkg: "foo/bar", File: "/src/bar/gen.go", Func: "Gen[...]", Line: 100},
			str:   "Pkg:foo/bar Func:Gen[...] File:/src/bar/gen.go:100",
		},
		"malformed escape": {
			frame: runtime.Frame{PC: 123, Function: "foo/b%zzar.F", File: "a.go", Line: 100},
			want:  debugger.Location{Pkg: "foo/b%zzar", File: "a.go", Func: "F", Line: 100},
			str:   "Pkg:foo/b%zzar Func:F File:a.go:100",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			f := debugger.FrameLocation(tc.frame)
			tester.AssertEqual(t, tc.want, f)
			tester.AssertEqual(t, tc.str, f.String())
		})
	}
}

func TestFramesLocations(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		frames []runtime.Frame
		want   []debugger.Location
	}{
		"empty": {
			frames: nil,
			want:   nil,
		},
		"1 frame": {
			frames: []runtime.Frame{
				{PC: 1, Function: "foo/bar.testFunc1", File: "test1.go", Line: 101},
			},
			want: []debugger.Location{
				{Pkg: "foo/bar", File: "test1.go", Func: "testFunc1", Line: 101},
			},
		},
		"2 frames": {
			frames: []runtime.Frame{
				{PC: 1, Function: "foo/bar.testFunc1", File: "test1.go", Line: 101},
				{PC: 1, Function: "bar/foo.testFunc2", File: "test2.go", Line: 102},
			},
			want: []debugger.Location{
				{Pkg: "foo/bar", File: "test1.go", Func: "testFunc1", Line: 101},
				{Pkg: "bar/foo", File: "test2.go", Func: "testFunc2", Line: 102},
			},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			fs := debugger.FramesLocations(tc.frames)
			if len(fs) != len(tc.want) {
				t.Errorf("length not match. want:%d got:%d", len(tc.want), len(fs))
			}
			for i, f := range fs {
				w := tc.want[i]
				tester.AssertEqual(t, w, f)
			}
		})
	}
}

func TestCallerFrame(t *testing.T) {
	t.Parallel()
	t.Run("skip=0", func(t *testing.T) {
		f := debugger.CallerFrame(0)
		tester.AssertEqual(t, true, strings.HasSuffix(f.File, "frame_test.go"))
		tester.AssertEqual(t, true, strings.HasSuffix(f.Function, "TestCallerFrame.func1"))
		tester.AssertEqual(t, true, f.Line > 0)
	})
	t.Run("skip=9999", func(t *testing.T) {
		f := debugger.CallerFrame(9999)
		tester.AssertEqual(t, "", f.File)
		tester.AssertEqual(t, "", f.Function)
		tester.AssertEqual(t, 0, f.Line)
	})

	t.Run("skip=-9999", func(t *testing.T) {
		f := debugger.CallerFrame(-9999)
		tester.AssertEqual(t, true, strings.HasSuffix(f.File, "runtime/extern.go"))
		tester.AssertEqual(t, true, strings.HasSuffix(f.Function, "runtime.Callers"))
		tester.AssertEqual(t, true, f.Line > 0)
	})
}

func TestCallerFrames(t *testing.T) {
	t.Parallel()

	t.Run("skip=0", func(t *testing.T) {
		fs := debugger.CallerFrames(0)
		tester.AssertEqual(t, true, len(fs) > 1)
		f := fs[0]
		tester.AssertEqual(t, true, strings.HasSuffix(f.File, "frame_test.go"))
		tester.AssertEqual(t, true, strings.HasSuffix(f.Function, "TestCallerFrames.func1"))
		tester.AssertEqual(t, true, f.Line > 0)
	})

	t.Run("skip=9999", func(t *testing.T) {
		fs := debugger.CallerFrames(9999)
		tester.AssertEqual(t, 0, len(fs))
	})

	t.Run("skip=-9999", func(t *testing.T) {
		fs := debugger.CallerFrames(-9999)
		tester.AssertEqual(t, true, len(fs) > 1)
		f := fs[0]
		tester.AssertEqual(t, true, strings.HasSuffix(f.File, "runtime/extern.go"))
		tester.AssertEqual(t, true, strings.HasSuffix(f.Function, "runtime.Callers"))
		tester.AssertEqual(t, true, f.Line > 0)
	})
}

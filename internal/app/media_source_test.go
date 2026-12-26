package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMediaAtLeast(t *testing.T) {
	for _, c := range []struct {
		installed, latest string
		want              bool
	}{
		{"1:26.3.5-1deepin1", "26.3.5", true}, {"25.1.4", "26.3.5", false}, {"26.3.6", "26.3.5", true}, {"26.3.5~rc1", "26.3.5", false}, {"", "26.3.5", false},
	} {
		if got := mediaAtLeast(c.installed, c.latest); got != c.want {
			t.Fatalf("%s: %v", c.installed, got)
		}
	}
}
func TestSourceMediaName(t *testing.T) {
	for _, name := range []string{"../source-26.3.5-1", "source-26.3.5-1/other", "source-26.3.5-abc"} {
		if mediaBundleName.MatchString(name) {
			t.Fatal(name)
		}
	}
	if !mediaBundleName.MatchString("source-26.3.5-123456") {
		t.Fatal("valid name rejected")
	}
}

func TestMediaCMakeArgsUseLocalHeaders(t *testing.T) {
	prefix := "/tmp/with space/source"
	args := strings.Join(mediaCMakeArgs(prefix), "\n")
	for _, want := range []string{"-DCMAKE_INCLUDE_PATH=" + prefix + "/include", `-DCMAKE_C_FLAGS=-I"` + prefix + `/include"`, `-DCMAKE_CXX_FLAGS=-I"` + prefix + `/include"`} {
		if !strings.Contains(args, want) {
			t.Fatalf("missing %s", want)
		}
	}
}
func TestMissingMediaHeaderFailsBeforeCompiler(t *testing.T) {
	m := &Application{}
	if err := m.checkMediaHeaders(t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), "va.h") {
		t.Fatal(err)
	}
}
func TestBuildDiagnosticsPreserved(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "meson-log.txt")
	if err := os.WriteFile(path, []byte("dependency not found"), 0600); err != nil {
		t.Fatal(err)
	}
	m := &Application{}
	m.logBuildFile(path)
	if !strings.Contains(m.r.Log, "dependency not found") {
		t.Fatal(m.r.Log)
	}
}

func TestMediaCMakeArgsUseLocalLinker(t *testing.T) {
	prefix := "/tmp/with space/source"
	args := strings.Join(mediaCMakeArgs(prefix), "\n")
	for _, kind := range []string{"SHARED", "MODULE", "EXE"} {
		want := "-DCMAKE_" + kind + `_LINKER_FLAGS=-L"` + prefix + `/lib"`
		if !strings.Contains(args, want) {
			t.Fatal(want, args)
		}
	}
}

// Exercise the actual native compiler/linker with a staged stand-in library;
// this is a toolchain regression test, not a GPU or real LibVA test.
func TestMediaLinkProbeStagedLibrary(t *testing.T) {
	for _, cmd := range []string{"cc", "c++", "pkg-config", "ldd"} {
		if !has(cmd) {
			t.Skip("missing native tool: " + cmd)
		}
	}
	root := t.TempDir()
	prefix := filepath.Join(root, "prefix")
	for _, sub := range []string{"include/va", "lib/pkgconfig"} {
		if err := os.MkdirAll(filepath.Join(prefix, sub), 0700); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		prefix + "/include/va/va.h":        "#ifdef __cplusplus\nextern \"C\" {\n#endif\n#define VA_STATUS_SUCCESS 0\nconst char *vaErrorStr(int status);\n#ifdef __cplusplus\n}\n#endif\n",
		root + "/va.c":                     "const char *vaErrorStr(int status) { return \"ok\"; }\n",
		prefix + "/lib/pkgconfig/libva.pc": "prefix=" + prefix + "\nlibdir=${prefix}/lib\nincludedir=${prefix}/include\nName: libva\nDescription: linker test fixture\nVersion: 1.0\nLibs: -L${libdir} -lva\nCflags: -I${includedir}\n",
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := capture(root, nil, "cc", "-shared", "-fPIC", "-Wl,-soname,libva.so.2", root+"/va.c", "-o", prefix+"/lib/libva.so.2"); err != nil {
		t.Fatal(out, err)
	}
	if err := os.Symlink("libva.so.2", prefix+"/lib/libva.so"); err != nil {
		t.Fatal(err)
	}
	env := append(baseEnv(), "PKG_CONFIG_PATH="+prefix+"/lib/pkgconfig", "LD_LIBRARY_PATH="+prefix+"/lib", "LIBRARY_PATH="+prefix+"/lib")
	m := &Application{}
	if err := m.checkMediaLink(prefix, root, env); err != nil {
		t.Fatal(err, m.r.Log)
	}
	if err := os.Remove(prefix + "/lib/libva.so"); err != nil {
		t.Fatal(err)
	}
	if err := m.checkMediaLink(prefix, root, env); err == nil || !strings.Contains(err.Error(), "libva.so") {
		t.Fatal(err)
	}
}

package app

import (
	"context"
	"debug/elf"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"graphicsmanager.local/community/internal/adapters/outbound/upstream"
)

const rayTracingLibrary = "libze_intel_gpu_raytracing.so"

// Keep RTAS in the candidate bridge only. Never replace native libraries or
// inject another libtbb into Blender's runtime.
func (m *Application) buildBridgeRTAS(bundle string) error {
	for _, tool := range []string{"git", "cmake", "ninja", "cc", "c++"} {
		if !has(tool) {
			if err := m.adminRun("media-build-dependencies"); err != nil {
				return fmt.Errorf("RTAS: dependencias: %w", err)
			}
			break
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	tag, err := upstream.New().RayTracingTag(ctx)
	if err != nil {
		return fmt.Errorf("RTAS: publicación estable: %w", err)
	}
	work, err := os.MkdirTemp(filepath.Dir(bundle), ".rtas-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	src, build := filepath.Join(work, "source"), filepath.Join(work, "build")
	env := append(baseEnv(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0")
	m.status("Compilando Intel Level Zero Ray Tracing Support " + tag + "…")
	if err = m.runBuild("RTAS", work, env, "git", "clone", "--depth", "1", "--branch", tag, "--single-branch", "https://github.com/intel/level-zero-raytracing-support.git", src); err != nil {
		return err
	}
	commit, err := capture(src, env, "git", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	// Intel's supported static TBB mode avoids ABI conflicts with application TBB.
	if err = m.runBuild("RTAS", work, env, "cmake", "-S", src, "-B", build, "-G", "Ninja", "-DCMAKE_BUILD_TYPE=Release", "-DZE_RAYTRACING_TBB=build_static", "-DZE_RAYTRACING_SYCL_TESTS=OFF", "-DTBB_TEST=OFF", "-DTBB_DISABLE_HWLOC_AUTOMATIC_SEARCH=ON"); err != nil {
		return err
	}
	jobs := strconv.Itoa(max(1, min(4, runtime.NumCPU())))
	if err = m.runBuild("RTAS", work, env, "cmake", "--build", build, "--parallel", jobs, "--target", "embree_rthwif"); err != nil {
		return err
	}
	candidate := findFile(build, rayTracingLibrary)
	if candidate == "" {
		return errors.New("RTAS: no se encontró la biblioteca compilada")
	}
	if err = verifyStaticRTAS(candidate); err != nil {
		return err
	}
	lib := filepath.Join(bundle, "lib")
	// Remove only RTAS files in the NEW, uncommitted bundle, never system files.
	for _, path := range glob(filepath.Join(lib, rayTracingLibrary+"*")) {
		if err = os.Remove(path); err != nil {
			return err
		}
	}
	if err = copyFile(candidate, filepath.Join(lib, rayTracingLibrary), 0600); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(bundle, ".rtas-source"), []byte(tag+" "+strings.TrimSpace(commit)+"\n"), 0600); err != nil {
		return err
	}
	for _, name := range []string{"LICENSE.txt", "third-party-programs.txt", "third-party-programs-TBB.txt"} {
		if exists(filepath.Join(src, name)) {
			if err = copyFile(filepath.Join(src, name), filepath.Join(bundle, "rtas-"+name), 0600); err != nil {
				return err
			}
		}
	}
	m.log("RTAS " + tag + " compilado con TBB estático; pendiente de render real.")
	return nil
}

func verifyStaticRTAS(path string) error {
	f, err := elf.Open(path)
	if err != nil {
		return fmt.Errorf("RTAS: ELF: %w", err)
	}
	defer f.Close()
	if f.Class != elf.ELFCLASS64 || f.Machine != elf.EM_X86_64 || f.Type != elf.ET_DYN {
		return errors.New("RTAS: ABI ELF inesperada")
	}
	libs, err := f.ImportedLibraries()
	if err != nil {
		return err
	}
	for _, lib := range libs {
		if strings.HasPrefix(lib, "libtbb") {
			return fmt.Errorf("RTAS: dependencia TBB dinámica inesperada: %s", lib)
		}
	}
	return nil
}

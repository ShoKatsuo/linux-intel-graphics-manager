package app

import (
	"errors"
	"graphicsmanager.local/community/internal/domain/maintenance"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallTasksContinueAfterIndependentFailure(t *testing.T) {
	m := &Application{}
	ran := false
	err := m.runInstallTasks([]installTask{{"compute", true, func() error { return errors.New("failure") }}, {"media", true, func() error { return errComponentSkipped }}, {"manager", true, func() error { ran = true; return nil }}})
	if err == nil || !ran || !strings.HasPrefix(m.r.Results["manager"], "Completado") || !strings.HasPrefix(m.r.Results["media"], "Omitido") {
		t.Fatalf("unexpected results: %+v %v", m.r.Results, err)
	}
}
func TestLegacyLayout(t *testing.T) {
	dir := t.TempDir()
	if legacyLayout(dir, "compute") {
		t.Fatal("empty folder recognized")
	}
	lib := filepath.Join(dir, "usr/lib")
	if err := os.MkdirAll(lib, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"libze_intel_gpu.so.1", "libigdrcl.so"} {
		if err := os.WriteFile(filepath.Join(lib, name), []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if !legacyLayout(dir, "compute") || recognizedLocal(dir, "compute") {
		t.Fatal("legacy detection must not confer managed ownership")
	}
}

func TestManagedOwnershipNotInferredFromValidation(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".validated"), []byte("validated"), 0600); err != nil {
		t.Fatal(err)
	}
	if !recognizedLocal(dir, "media") || managedLocal(dir, "media") {
		t.Fatal("external validation marker implies ownership")
	}
	if err := markManagedLocal(dir, "media"); err != nil {
		t.Fatal(err)
	}
	if !managedLocal(dir, "media") || managedLocal(dir, "compute") {
		t.Fatal("wrong managed marker")
	}
}
func TestArcMediaProfiles(t *testing.T) {
	var lines []string
	for _, profile := range []string{"VAProfileH264Main", "VAProfileHEVCMain", "VAProfileAV1Profile0"} {
		lines = append(lines, profile+": VAEntrypointVLD", profile+": VAEntrypointEncSlice")
	}
	if !arcMediaProfilesOK(strings.Join(lines, "\n")) {
		t.Fatal("valid capabilities rejected")
	}
	if arcMediaProfilesOK(strings.Join(lines[:len(lines)-1], "\n")) {
		t.Fatal("AV1 encode regression accepted")
	}
}

func TestUnavailableUpdateIsNotFailure(t *testing.T) {
	m := &Application{}
	err := m.runInstallTasks([]installTask{{"graphics", true, func() error { return errComponentUnavailable }}, {"media", true, func() error { return errComponentSkipped }}})
	if err != nil || !strings.HasPrefix(m.r.Results["graphics"], "Conservado:") || !strings.HasPrefix(m.r.Results["media"], "Omitido:") {
		t.Fatalf("%v: %+v", err, m.r.Results)
	}
}

func TestMaintenanceStopsRemainingTransactions(t *testing.T) {
	m := &Application{}
	ran := false
	err := m.runInstallTasks([]installTask{{"compute", true, func() error { return maintenance.ErrRequired }}, {"media", true, func() error { ran = true; return nil }}})
	if !errors.Is(err, maintenance.ErrRequired) || ran || !strings.HasPrefix(m.r.Results["compute"], "Conservado:") {
		t.Fatal(err, ran, m.r.Results)
	}
}

func TestDriverInstallTasksAreApplicationIndependent(t *testing.T) {
	m := &Application{}
	tasks := m.driverInstallTasks(Request{Mesa: true, Compute: true, Media: true, InstallManager: true, Mode: "clean"})
	if len(tasks) != 5 {
		t.Fatalf("unexpected driver tasks: %d", len(tasks))
	}
	want := []string{"Firmware y microcódigo Intel", "Graphics Driver (Mesa / Vulkan)", "Intel Compute Runtime", "Intel Media Driver", "Graphics Software"}
	for i, task := range tasks {
		if task.name != want[i] {
			t.Fatalf("unexpected install task %q", task.name)
		}
	}
}

type managerMaintenanceAdmin struct{ calls []string }

func (a *managerMaintenanceAdmin) Alive() bool { return true }
func (a *managerMaintenanceAdmin) Close()      {}
func (a *managerMaintenanceAdmin) Run(args ...string) error {
	a.calls = append(a.calls, strings.Join(args, " "))
	return maintenance.ErrRequired
}
func TestManagerMaintenanceErrorDoesNotRequestRestart(t *testing.T) {
	old := product
	product = "installer"
	defer func() { product = old }()
	admin := &managerMaintenanceAdmin{}
	m := &Application{admin: admin}
	err := m.runInstallTasks([]installTask{{"Graphics Software", true, func() error { return m.installManagerPackage(true) }}})
	if err == nil || errors.Is(err, maintenance.ErrRequired) || !strings.HasPrefix(m.r.Results["Graphics Software"], "Detenido:") || len(admin.calls) != 1 || admin.calls[0] != "install-manager" {
		t.Fatal(err, m.r.Results, admin.calls)
	}
}

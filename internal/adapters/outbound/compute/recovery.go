package compute

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	integration "graphicsmanager.local/community/internal/adapters/outbound/integration"
	"graphicsmanager.local/community/internal/domain/aptplan"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

const recoveryRoot = "/var/lib/intel-graphics-assistant/recovery"

type recoveryPoint struct {
	Changes  []aptplan.Change
	Archives map[string]string
	Hashes   map[string]string
	Created  time.Time
}

func recoveryDirectory() error {
	if e := os.MkdirAll(recoveryRoot, 0700); e != nil {
		return e
	}
	i, e := os.Lstat(recoveryRoot)
	if e != nil || !i.IsDir() || i.Mode().Perm() != 0700 || i.Sys().(*syscall.Stat_t).Uid != 0 {
		return errors.New("unsafe recovery directory")
	}
	return nil
}
func points() []string {
	entries, _ := os.ReadDir(recoveryRoot)
	var out []string
	for _, x := range entries {
		if x.IsDir() && strings.HasPrefix(x.Name(), "point-") {
			p := filepath.Join(recoveryRoot, x.Name())
			if _, e := readPoint(p); e == nil {
				out = append(out, p)
			}
		}
	}
	sort.Strings(out)
	return out
}
func readPoint(path string) (recoveryPoint, error) {
	var p recoveryPoint
	if filepath.Dir(path) != recoveryRoot {
		return p, errors.New("invalid recovery path")
	}
	i, e := os.Lstat(path)
	if e != nil || !i.IsDir() || i.Mode().Perm() != 0700 || i.Sys().(*syscall.Stat_t).Uid != 0 {
		return p, errors.New("unsafe recovery point")
	}
	b, e := os.ReadFile(filepath.Join(path, "manifest.json"))
	if e != nil {
		return p, e
	}
	e = json.Unmarshal(b, &p)
	if e != nil || len(p.Archives) == 0 {
		return p, errors.New("invalid recovery manifest")
	}
	return p, nil
}

// Capture exact previous package archives before modifying any installed version.
// A missing archive is a hard stop, not a false promise of rollback.
func backup(ctx context.Context, changes []aptplan.Change) error {
	var old []aptplan.Change
	for _, c := range changes {
		if c.Old != "" && c.Old != c.New {
			old = append(old, c)
		}
	}
	if len(old) == 0 {
		return nil
	}
	if e := recoveryDirectory(); e != nil {
		return e
	}
	if len(points()) >= 3 {
		return errors.New("Se alcanzaron tres puntos de recuperación. Limpia copias anteriores desde Asistencia antes de actualizar.")
	}
	d, e := os.MkdirTemp(recoveryRoot, ".pending-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(d)
	p := recoveryPoint{Changes: old, Archives: map[string]string{}, Hashes: map[string]string{}, Created: time.Now()}
	for _, c := range old {
		stage, e := os.MkdirTemp(d, "archive-")
		if e != nil {
			return e
		}
		cmd := exec.CommandContext(ctx, "/usr/bin/apt-get", "-o", "APT::Get::AllowUnauthenticated=false", "download", c.Spec(c.Old))
		cmd.Dir = stage
		cmd.Env = systemEnv()
		o, e := cmd.CombinedOutput()
		if e != nil {
			// A previously installed vendor reference may no longer be indexed by APT.
			recovered := recoverVendorArchive(ctx, c, stage)
			for _, a := range artifacts() {
				if recovered {
					break
				}
				if !strings.HasPrefix(a.Name, c.Package+"_"+c.Old+"_") {
					continue
				}
				dest := filepath.Join(stage, a.Name)
				if er := download(ctx, a, dest); er != nil {
					os.Remove(dest)
					continue
				}
				actual, er := metadata(ctx, dest)
				if er == nil && actual.Package == c.Package && actual.Arch == c.Arch && actual.New == c.Old {
					recovered = true
					break
				}
				os.Remove(dest)
			}
			if !recovered {
				return fmt.Errorf("No se puede conservar %s: %s", c.Spec(c.Old), o)
			}
		}
		files, _ := filepath.Glob(filepath.Join(stage, "*.deb"))
		if len(files) != 1 {
			return errors.New("unexpected recovery archive count")
		}
		actual, e := metadata(ctx, files[0])
		if e != nil || actual.Package != c.Package || actual.Arch != c.Arch || actual.New != c.Old {
			return errors.New("recovery archive metadata mismatch")
		}
		name := c.Package + "_" + c.Arch + ".deb"
		dest := filepath.Join(d, name)
		if e = os.Rename(files[0], dest); e != nil {
			return e
		}
		if e = os.Chmod(dest, 0600); e != nil {
			return e
		}
		os.Remove(stage)
		key := c.Spec(c.Old)
		p.Archives[key] = name
		p.Hashes[key], e = digestFile(dest)
		if e != nil {
			return e
		}
	}
	b, e := json.Marshal(p)
	if e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(d, "manifest.json"), b, 0600); e != nil {
		return e
	}
	return os.Rename(d, filepath.Join(recoveryRoot, "point-"+time.Now().UTC().Format("20060102T150405.000000000")))
}
func recoveryLock() (func(), error) {
	if e := recoveryDirectory(); e != nil {
		return nil, e
	}
	f, e := os.OpenFile(filepath.Join(recoveryRoot, "lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return nil, e
	}
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		return nil, errors.New("another driver transaction is running")
	}
	return func() { f.Close() }, nil
}
func recoverNative(ctx context.Context, action string) error {
	copies := points()
	if len(copies) == 0 {
		return errors.New("No hay puntos de recuperación nativos disponibles")
	}
	if action == "clean" {
		for _, d := range copies[:len(copies)-1] {
			if e := os.RemoveAll(d); e != nil {
				return e
			}
		}
		fmt.Println("Copias anteriores retiradas; se conserva la más reciente.")
		return nil
	}
	path := copies[len(copies)-1]
	p, e := readPoint(path)
	if e != nil {
		return e
	}
	installed := db(ctx)
	expected := []aptplan.Change{}
	files := []string{}
	dir, e := os.MkdirTemp("/tmp", "iga-compute-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	if e = os.Chmod(dir, 0755); e != nil {
		return e
	}
	for _, c := range p.Changes {
		if installed[c.Package+":"+c.Arch] != c.New {
			return errors.New("La instalación actual cambió; no se puede restaurar este punto de forma segura: " + c.Package)
		}
		key := c.Spec(c.Old)
		name := p.Archives[key]
		if name == "" || filepath.Base(name) != name {
			return errors.New("invalid recovery archive")
		}
		src := filepath.Join(path, name)
		h, e := digestFile(src)
		if e != nil || h != p.Hashes[key] {
			return errors.New("recovery checksum mismatch")
		}
		dest := filepath.Join(dir, name)
		in, e := os.Open(src)
		if e != nil {
			return e
		}
		out, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if e != nil {
			in.Close()
			return e
		}
		_, e = io.Copy(out, in)
		in.Close()
		ce := out.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
		files = append(files, dest)
		expected = append(expected, aptplan.Change{Package: c.Package, Arch: c.Arch, Old: c.New, New: c.Old})
	}
	options := []string{"--no-remove", "--no-install-recommends", "--allow-downgrades", "-o", "APT::Get::AllowUnauthenticated=false"}
	o, e := run(ctx, "/usr/bin/apt-get", append(append([]string{"-s"}, options...), append([]string{"install"}, files...)...)...)
	if e != nil {
		return fmt.Errorf("recovery simulation: %s", o)
	}
	changes, e := aptplan.Parse(o, installed)
	if e != nil || !aptplan.Equal(changes, expected) {
		return errors.New("El plan de restauración afectaría otros paquetes; se conserva el sistema")
	}
	if action == "inspect" {
		fmt.Printf("Copia verificada: %d paquetes anteriores; SHA-256 y simulación APT correctos. No es una instantánea completa.\n", len(expected))
		return nil
	}
	manifest := filepath.Join(dir, "transaction.json")
	b, e := json.Marshal(transaction{Changes: expected, Hashes: p.Hashes})
	if e != nil {
		return e
	}
	if e = os.WriteFile(manifest, b, 0600); e != nil {
		return e
	}
	options = append(options, "--assume-yes", "-o", "DPkg::Pre-Install-Pkgs::="+Helper+" verify-archives "+manifest, "install")
	cmd := exec.Command("/usr/bin/apt-get", append(options, files...)...)
	cmd.Env = systemEnv()
	cmd.Dir = "/"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e = cmd.Run(); e != nil {
		return e
	}
	after := db(ctx)
	for _, c := range expected {
		if after[c.Package+":"+c.Arch] != c.New {
			return errors.New("recovery verification failed")
		}
	}
	versions := map[string]string{}
	for _, c := range expected {
		versions[c.Package+":"+c.Arch] = c.New
	}
	if e = integration.Advance(ctx, versions); e != nil {
		return e
	}
	fmt.Println("Versiones anteriores restauradas. Se mantienen las dependencias nuevas.")
	return nil
}

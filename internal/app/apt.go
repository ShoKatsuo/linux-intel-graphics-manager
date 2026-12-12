package app

import (
	"errors"
	"fmt"
	"graphicsmanager.local/community/internal/aptplan"
	"graphicsmanager.local/community/internal/catalog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func graphAllowed(p string) bool {
	if p == "libvulkan1" || regexp.MustCompile(`^libllvm[0-9]+$`).MatchString(p) {
		return true
	}
	for _, n := range catalog.MesaPackages {
		if p == n {
			return true
		}
	}
	return false
}

type APT struct {
	Dir, Conf string
	HWE       bool
}

func newAPT(log func(string), useHWE bool) (*APT, error) {
	t, e := os.MkdirTemp("", "igm-apt-")
	if e != nil {
		return nil, e
	}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(t)
		}
	}()
	for _, p := range []string{"lists/partial", "cache/archives/partial", "sources"} {
		if e = mkdir(filepath.Join(t, p)); e != nil {
			return nil, e
		}
	}
	for _, p := range glob("/var/lib/apt/lists/*") {
		i, e := os.Stat(p)
		if e != nil || !i.Mode().IsRegular() || filepath.Base(p) == "lock" || strings.Contains(p, "Contents") {
			continue
		}
		if e = copyFile(p, filepath.Join(t, "lists", filepath.Base(p)), 0600); e != nil {
			return nil, e
		}
	}
	src := filepath.Join(t, "sources.list")
	if exists("/etc/apt/sources.list") {
		e = copyFile("/etc/apt/sources.list", src, 0600)
	} else {
		e = os.WriteFile(src, nil, 0600)
	}
	if e != nil {
		return nil, e
	}
	found := strings.Contains(read(src), strings.TrimSuffix(catalog.HWE, "/"))
	for _, pat := range []string{"*.list", "*.sources"} {
		for _, p := range glob("/etc/apt/sources.list.d/" + pat) {
			if strings.Contains(read(p), strings.TrimSuffix(catalog.HWE, "/")) {
				found = true
			}
			if e = copyFile(p, filepath.Join(t, "sources", filepath.Base(p)), 0600); e != nil {
				return nil, e
			}
		}
	}
	hp := filepath.Join(t, "hwe.list")
	if e = os.WriteFile(hp, []byte("deb "+catalog.HWE+" unstable main community commercial\n"), 0600); e != nil {
		return nil, e
	}
	conf := filepath.Join(t, "apt.conf")
	s := fmt.Sprintf("Dir::State::lists %q;\nDir::Cache %q;\nDir::Cache::pkgcache %q;\nDir::Cache::srcpkgcache %q;\nAPT::Get::List-Cleanup \"false\";\nAcquire::Languages \"none\";\nAcquire::IndexTargets::deb::Contents-deb::DefaultEnabled \"false\";\n#clear APT::Update::Pre-Invoke;\n#clear APT::Update::Post-Invoke;\n#clear APT::Update::Post-Invoke-Success;\n", t+"/lists", t+"/cache", t+"/cache/pkgcache.bin", t+"/cache/srcpkgcache.bin")
	if e = os.WriteFile(conf, []byte(s), 0600); e != nil {
		return nil, e
	}
	if useHWE {
		log("Consultando índices firmados de HWE sin cambiar repositorios del sistema…")
		o, e := capture("", nil, "apt-get", "-c", conf, "-o", "Dir::Etc::sourcelist="+hp, "-o", "Dir::Etc::sourceparts=-", "-o", "APT::Update::Error-Mode=any", "update")
		log(o)
		if e != nil {
			return nil, errf("No se pudo consultar HWE: %v", e)
		}
		if !found {
			if e = copyFile(hp, t+"/sources/igm-hwe.list", 0600); e != nil {
				return nil, e
			}
		}
	} else {
		log("Consultando repositorios estándar configurados, sin agregar HWE.")
		// Actualiza solo fuentes estándar ya configuradas; nunca inventa suites.
		var lines []string
		for _, f := range append([]string{src}, glob(t+"/sources/*.list")...) {
			for _, l := range strings.Split(read(f), "\n") {
				l = strings.TrimSpace(l)
				if strings.HasPrefix(l, "deb ") && (strings.Contains(l, "https://community-packages.deepin.com/beige") || strings.Contains(l, "https://community-packages.deepin.com/driver-25")) {
					lines = append(lines, l)
				}
			}
		}
		if len(lines) > 0 {
			official := t + "/official.list"
			if e = os.WriteFile(official, []byte(strings.Join(lines, "\n")+"\n"), 0600); e != nil {
				return nil, e
			}
			o, er := capture("", nil, "apt-get", "-c", conf, "-o", "Dir::Etc::sourcelist="+official, "-o", "Dir::Etc::sourceparts=-", "-o", "APT::Update::Error-Mode=any", "update")
			log(o)
			if er != nil {
				return nil, errf("No se pudo actualizar los índices estándar: %v", er)
			}
		} else {
			log("No se reconocieron fuentes estándar en formato .list; solo se revisan índices disponibles. No se garantiza que estén al día.")
		}

	}
	s += fmt.Sprintf("Dir::Etc::sourcelist %q;\nDir::Etc::sourceparts %q;\n", src, t+"/sources")
	if e = os.WriteFile(conf, []byte(s), 0600); e != nil {
		return nil, e
	}
	ok = true
	return &APT{t, conf, useHWE}, nil
}
func (a *APT) close() { os.RemoveAll(a.Dir) }
func (a *APT) versions(p string) []string {
	o, _ := capture("", nil, "apt-cache", "-c", a.Conf, "madison", p)
	v := []string{}
	for _, l := range strings.Split(o, "\n") {
		f := strings.Split(l, "|")
		if len(f) >= 3 {
			source := strings.TrimSpace(f[2])
			official := strings.Contains(source, "https://community-packages.deepin.com/beige") || strings.Contains(source, "https://community-packages.deepin.com/driver-25")
			alternate := strings.Contains(source, catalog.HWE) || strings.Contains(source, strings.TrimSuffix(catalog.HWE, "/"))
			if !official && !(a.HWE && alternate) {
				continue
			}
			v = append(v, strings.TrimSpace(f[1]))
		}
	}
	sort.SliceStable(v, func(i, j int) bool { return newer(v[i], v[j]) })
	return v
}
func in(a []string, s string) bool {
	for _, x := range a {
		if x == s {
			return true
		}
	}
	return false
}
func (a *APT) targets(choice string, db map[string]string) ([]string, error) {
	mesaExact, vulkanExact := "", ""
	if choice == "tested" {
		mesaExact, vulkanExact = catalog.MesaReference, catalog.VulkanReference
	}
	mesaTargets, err := aptplan.Select(catalog.MesaPackages, db, a.versions, newer, catalog.MesaReference, mesaExact)
	if err != nil {
		return nil, err
	}
	vulkanTargets, err := aptplan.Select([]string{"libvulkan1"}, db, a.versions, newer, "", vulkanExact)
	if err != nil {
		return nil, err
	}
	return append(mesaTargets, vulkanTargets...), nil
}

func (m *Application) sim(dir string, apt *APT, args []string) ([]aptplan.Change, error) {
	a := []string{}
	if apt != nil {
		a = append(a, "-c", apt.Conf)
	}
	a = append(a, "-s")
	a = append(a, args...)
	o, e := capture(dir, nil, "apt-get", a...)
	m.log(o)
	if e != nil {
		return nil, errf("APT no puede resolver el plan: %v", e)
	}
	return aptplan.Parse(o, installed())
}
func planText(a []aptplan.Change) string {
	s := ""
	for _, c := range a {
		o := c.Old
		if o == "" {
			o = "Nuevo"
		}
		s += fmt.Sprintf("%s:%s   %s → %s\n", c.Package, c.Arch, o, c.New)
	}
	if s == "" {
		s = "Sin cambios. Ya está actualizado."
	}
	return s
}
func (m *Application) mesa(r Request) error {
	if e := allowed(); e != nil {
		return e
	}
	a, e := newAPT(m.log, r.Choice == "hwe")
	if e != nil {
		return e
	}
	defer a.close()
	db := installed()
	if r.Choice != "hwe" {
		vs := a.versions("libgl1-mesa-dri:amd64")
		old := db["libgl1-mesa-dri:amd64"]
		if len(vs) == 0 || newer(catalog.MesaReference, vs[0]) {
			if r.Mode != "clean" && old != "" && !newer(catalog.MesaReference, old) && (len(vs) == 0 || !newer(vs[0], old)) {
				p := "Se conserva Mesa " + old + " (versión instalada igual o superior a la referencia validada). HWE opcional para consultar novedades; no se reduce la versión."
				m.mu.Lock()
				m.r.Plan = p
				m.mu.Unlock()
				m.log(p)
				return nil
			}
			return errors.New("Los índices estándar no ofrecen la referencia Mesa validada para B580. Puedes consultar HWE de Deepin o conservar los controladores actuales. No se modifica el sistema.")
		}
	}
	targets, e := a.targets(r.Choice, db)
	if e != nil {
		return e
	}
	opts := []string{"--no-remove", "--no-install-recommends"}
	if r.Mode == "clean" {
		opts = append(opts, "--reinstall")
	}
	opts = append(opts, "install")
	changes, e := m.sim("", a, append(append([]string{}, opts...), targets...))
	if e != nil {
		return e
	}
	for _, c := range changes {
		if !graphAllowed(c.Package) || (strings.HasPrefix(c.Package, "libllvm") && c.Old != "" && c.Old != c.New) {
			return errf("Plan fuera del alcance gráfico: %s. Se bloquea sin modificar el sistema.", c.Package)
		}
	}
	p := planText(changes)
	m.mu.Lock()
	m.r.Plan = p
	m.mu.Unlock()
	m.log(p)
	m.mu.Lock()
	m.r.SystemChangesRequired = len(changes) > 0
	m.mu.Unlock()
	return nil
}
func (m *Application) deps(pkgs []string) error {
	args := append([]string{"--no-remove", "--no-install-recommends", "install"}, pkgs...)
	ch, e := m.sim("", nil, args)
	if e != nil {
		return e
	}
	for _, c := range ch {
		if c.Old != "" {
			return errf("Dependencias requieren actualizar %s. Bloqueado.", c.Package)
		}
	}
	if len(ch) == 0 {
		return nil
	}
	return errSystemChangesDisabled
}

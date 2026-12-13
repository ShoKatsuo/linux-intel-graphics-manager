package compute

import (
	"context"
	"errors"
	"fmt"
	usecase "graphicsmanager.local/community/internal/application/compute"
	"graphicsmanager.local/community/internal/catalog"
	"graphicsmanager.local/community/internal/domain/aptplan"
	domain "graphicsmanager.local/community/internal/domain/compute"
	"strings"
)

func candidateArch(ctx context.Context, p string) string {
	o, _ := run(ctx, "/usr/bin/apt-cache", "policy", p)
	for _, l := range strings.Split(o, "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l), "Candidate: "); ok && v != "(none)" {
			return v
		}
	}
	return ""
}
func stackPlan(ctx context.Context, scope string) (domain.Plan, error) {
	p := domain.Plan{Source: scope}
	installed := db(ctx)
	for _, pkg := range domain.StackPackages(scope) {
		if scope == "media" && strings.HasPrefix(pkg, "intel-media-va-driver") && installed["intel-media-va-driver:amd64"] == "" && installed["intel-media-va-driver-non-free:amd64"] == "" {
			want := "intel-media-va-driver-non-free"
			if candidateArch(ctx, want+":amd64") == "" {
				want = "intel-media-va-driver"
			}
			if pkg != want {
				continue
			}
		} else if !domain.IncludeStackPackage(scope, pkg, installed) {
			continue
		}
		for _, arch := range []string{"amd64", "i386", "all"} {
			old := installed[pkg+":"+arch]
			if arch != "amd64" && old == "" {
				continue
			}
			if arch == "amd64" && installed[pkg+":all"] != "" {
				continue
			}
			if scope == "platform" && old == "" && pkg != "intel-microcode" {
				continue
			}
			spec := aptplan.Change{Package: pkg, Arch: arch}
			name := strings.Split(spec.Spec("x"), "=")[0]
			v := candidateArch(ctx, name)
			if v == "" {
				if old != "" {
					continue
				}
				if scope == "graphics" {
					return p, fmt.Errorf("missing candidate: %s", pkg)
				}
				continue
			}
			if scope == "graphics" && pkg == "libgl1-mesa-dri" && arch == "amd64" && !AtLeast(v, catalog.MesaReference) && (old == "" || !AtLeast(old, catalog.MesaReference)) {
				return p, errors.New("Mesa disponible no alcanza la referencia validada para B580; revisa una fuente compatible")
			}
			if old != "" && AtLeast(old, v) {
				continue
			}
			p.Targets = append(p.Targets, spec.Spec(v))
		}
	}
	if len(p.Targets) == 0 {
		return p, nil
	}
	args := append([]string{"-s", "--no-remove", "--no-install-recommends", "install"}, p.Targets...)
	out, e := run(ctx, "/usr/bin/apt-get", args...)
	if e != nil {
		return p, fmt.Errorf("APT simulation: %s", out)
	}
	p.Changes, e = aptplan.Parse(out, installed)
	if e != nil {
		return p, e
	}
	if e = domain.ValidateStack(scope, p.Changes, AtLeast); e != nil {
		return p, e
	}
	return p, nil
}
func (a Adapter) PrepareStack(ctx context.Context, scope string) (usecase.Prepared, error) {
	p, e := stackPlan(ctx, scope)
	return usecase.Prepared{Plan: p}, e
}
func (a Adapter) ApplyStack(ctx context.Context, p usecase.Prepared) error {
	if !domain.IsStack(p.Plan.Source) {
		return errors.New("invalid scope")
	}
	return a.Apply(ctx, p)
}

func (a Adapter) VerifyStack(ctx context.Context, p usecase.Prepared) error {
	installed := db(ctx)
	for _, c := range p.Plan.Changes {
		if installed[c.Package+":"+c.Arch] != c.New {
			return fmt.Errorf("installed version does not match reviewed plan: %s", c.Package)
		}
	}
	return nil
}

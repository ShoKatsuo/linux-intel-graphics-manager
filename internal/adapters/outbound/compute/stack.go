package compute

import (
	"context"
	"errors"
	"fmt"
	"graphicsmanager.local/community/internal/adapters/outbound/apt"
	usecase "graphicsmanager.local/community/internal/application/compute"
	"graphicsmanager.local/community/internal/catalog"
	"graphicsmanager.local/community/internal/domain/aptplan"
	domain "graphicsmanager.local/community/internal/domain/compute"
	"strings"
)

func candidateArch(ctx context.Context, scope, p string) string {
	repository := apt.Repository{}
	if scope == "platform" {
		v, _ := repository.Candidate(ctx, p)
		return v
	}
	v, _ := repository.Newest(ctx, p)
	return v
}

// Resolve Mesa as a single source-version cohort across installed architectures.
// Do not select a newer amd64 build at the expense of Steam/Wine i386 libraries.
func mesaTargets(ctx context.Context, installed map[string]string) ([]string, error) {
	repository := apt.Repository{}
	return aptplan.Select(catalog.MesaPackages, installed, func(pkg string) []string {
		v, _ := repository.Versions(ctx, pkg)
		return v
	}, func(a, b string) bool {
		n, e := repository.Compare(ctx, a, b)
		return e == nil && n > 0
	}, catalog.MesaReference, "")
}

func stackPlan(ctx context.Context, scope string) (domain.Plan, error) {
	p := domain.Plan{Source: scope}
	installed := db(ctx)
	var cohort []string
	if scope == "graphics" {
		targets, err := mesaTargets(ctx, installed)
		if err != nil {
			return p, err
		}
		cohort = targets
		for _, target := range targets {
			key, version, _ := strings.Cut(target, "=")
			if installed[key] != version {
				p.Targets = append(p.Targets, target)
			}
		}
	}
	for _, pkg := range domain.StackPackages(scope) {
		if scope == "graphics" && pkg != "libvulkan1" {
			continue
		}
		if scope == "media" && strings.HasPrefix(pkg, "intel-media-va-driver") && installed["intel-media-va-driver:amd64"] == "" && installed["intel-media-va-driver-non-free:amd64"] == "" {
			want := "intel-media-va-driver-non-free"
			if candidateArch(ctx, scope, want+":amd64") == "" {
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
			v := candidateArch(ctx, scope, name)
			if v == "" {
				if old != "" {
					continue
				}
				if scope == "graphics" {
					return p, fmt.Errorf("missing candidate: %s", pkg)
				}
				continue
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
	// Include already-current members of the Mesa cohort as exact constraints.
	for _, target := range cohort {
		if !contains(p.Targets, target) {
			p.Targets = append(p.Targets, target)
		}
	}
	args := append([]string{"-s", "--no-remove", "--no-install-recommends", "-o", "APT::Get::AllowUnauthenticated=false", "install"}, p.Targets...)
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
	if e = aptplan.ValidateTargets(p.Targets, installed, p.Changes); e != nil {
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

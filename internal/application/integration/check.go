// Package integration coordinates the baseline check without Linux-specific dependencies.
package integration

import (
	"context"
	"graphicsmanager.local/community/internal/domain/integration"
)

type Port interface {
	Installed(context.Context) (map[string]string, error)
	CompareVersions(context.Context, string, string) (int, error)
}

func Check(ctx context.Context, p Port, baseline map[string]string) ([]integration.Change, error) {
	installed, e := p.Installed(ctx)
	if e != nil {
		return nil, e
	}
	return integration.Compare(baseline, installed, func(a, b string) (int, error) { return p.CompareVersions(ctx, a, b) })
}

// Package compute coordinates planning, consent and native verification.
package compute

import (
	"context"
	"errors"
	"fmt"
	"graphicsmanager.local/community/internal/domain/compute"
)

type Prepared struct {
	Plan      compute.Plan
	Directory string
}
type Port interface {
	Ready(context.Context) bool
	Prepare(context.Context) (Prepared, error)
	Apply(context.Context, Prepared) error
	Verify(context.Context) error
	Cleanup(Prepared)
}

func Install(ctx context.Context, p Port, approve func(compute.Plan) bool) error {
	if p.Ready(ctx) {
		return ErrCurrent
	}
	prepared, err := p.Prepare(ctx)
	if err != nil {
		return err
	}
	defer p.Cleanup(prepared)
	if len(prepared.Plan.Changes) == 0 {
		if err = p.Verify(ctx); err != nil {
			return fmt.Errorf("no reinstall transaction is available and native verification failed: %w", err)
		}
		return ErrNoReinstall
	}
	if !approve(prepared.Plan) {
		return ErrCancelled
	}
	if err = p.Apply(ctx, prepared); err != nil {
		return err
	}
	return p.Verify(ctx)
}

var ErrNoReinstall = errors.New("native runtime verified, but neither APT nor official archives provided a reinstall transaction")

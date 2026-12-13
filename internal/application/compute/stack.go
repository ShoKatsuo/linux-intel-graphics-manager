package compute

import (
	"context"
	"errors"
	"graphicsmanager.local/community/internal/domain/compute"
)

var ErrCurrent = errors.New("no compatible repository changes")
var ErrCancelled = errors.New("transaction cancelled")

type StackPort interface {
	PrepareStack(context.Context, string) (Prepared, error)
	ApplyStack(context.Context, Prepared) error
	VerifyStack(context.Context, Prepared) error
}

func UpdateStack(ctx context.Context, p StackPort, scope string, approve func(compute.Plan) bool) error {
	prepared, e := p.PrepareStack(ctx, scope)
	if e != nil {
		return e
	}
	if len(prepared.Plan.Changes) == 0 {
		return ErrCurrent
	}
	if !approve(prepared.Plan) {
		return ErrCancelled
	}
	if e = p.ApplyStack(ctx, prepared); e != nil {
		return e
	}
	return p.VerifyStack(ctx, prepared)
}

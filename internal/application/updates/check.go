package updates

import (
	"context"
	domain "graphicsmanager.local/community/internal/domain/updates"
	"sync"
	"time"
)

type Repository interface {
	Candidate(context.Context, string) (string, error)
	Compare(context.Context, string, string) (int, error)
}
type Releases interface {
	Latest(context.Context, string) (version, source string, err error)
}

type Check struct {
	Repository Repository
	Releases   Releases
	Now        func() time.Time
}

// Execute does not install, refresh privileged indices, or change the validated catalog.
func (c Check) Execute(ctx context.Context, input []domain.Component, online bool) domain.Report {
	result := domain.Report{Components: append([]domain.Component(nil), input...), Online: online}
	var wg sync.WaitGroup
	for i := range result.Components {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			row := &result.Components[i]
			row.RepositoryStatus = "unknown"
			row.UpstreamStatus = "not_checked"
			if row.Package != "" && c.Repository != nil {
				if v, err := c.Repository.Candidate(ctx, row.Package); err == nil && v != "" && v != "(none)" {
					row.Candidate = v
					if row.Installed == "" {
						row.RepositoryStatus = "not_installed"
					} else if cmp, err := c.Repository.Compare(ctx, v, row.Installed); err == nil {
						switch {
						case cmp > 0:
							row.RepositoryStatus = "newer"
						case cmp == 0:
							row.RepositoryStatus = "equal"
						default:
							row.RepositoryStatus = "older"
						}
					}
				}
			}
			if online && c.Releases != nil {
				row.UpstreamStatus = "unavailable"
				v, url, err := c.Releases.Latest(ctx, row.ID)
				if err != nil {
					row.ApplyUpstream("", url, "unavailable")
				} else {
					row.ApplyUpstream(v, url, "observed")
				}

			}
		}(i)
	}
	wg.Wait()
	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	result.CheckedAt = now().UTC().Format(time.RFC3339)
	if online {
		result.UpstreamCheckedAt = result.CheckedAt
	}
	return result
}

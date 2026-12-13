package updates

import (
	"context"
	"errors"
	domain "graphicsmanager.local/community/internal/domain/updates"
	"testing"
	"time"
)

type repository struct{}

func (repository) Candidate(_ context.Context, p string) (string, error) {
	if p == "missing" {
		return "", errors.New("missing")
	}
	return "26.3.2-1", nil
}
func (repository) Compare(_ context.Context, a, b string) (int, error) {
	v, ok := domain.Compare(domain.Baseline(a), domain.Baseline(b))
	if !ok {
		return 0, errors.New("invalid")
	}
	return v, nil
}

type releases struct{}

func (releases) Latest(_ context.Context, id string) (string, string, error) {
	if id == "failed" {
		return "", "https://example.invalid", errors.New("offline")
	}
	return "26.4.1", "https://example.invalid", nil
}
func TestCheckSeparatesReferencesAndObservations(t *testing.T) {
	c := Check{Repository: repository{}, Releases: releases{}, Now: func() time.Time { return time.Unix(0, 0) }}
	input := []domain.Component{{ID: "mesa", Package: "mesa", Installed: "26.1.6-1", Reference: "26.1.6-1"}, {ID: "failed", Package: "missing"}, {ID: "media", Package: "media", Installed: "24.2.2-1", Local: "26.4.1", Reference: "26.3.5"}}
	offline := c.Execute(context.Background(), input, false)
	if offline.Components[0].RepositoryStatus != "newer" || offline.Components[0].UpstreamStatus != "not_checked" || offline.Online {
		t.Fatal(offline)
	}
	online := c.Execute(context.Background(), input, true)
	if online.Components[0].UpstreamStatus != "newer" || online.Components[0].Reference != input[0].Reference || online.Components[1].UpstreamStatus != "unavailable" || online.Components[2].UpstreamStatus != "newer" || online.Components[2].UpstreamBaseline != "24.2.2" || online.CheckedAt != "1970-01-01T00:00:00Z" {
		t.Fatal(online)
	}
	if input[0].Candidate != "" {
		t.Fatal("input mutated")
	}
}

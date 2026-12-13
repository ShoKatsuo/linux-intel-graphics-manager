package integration

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fake struct{ fail bool }

func (f fake) Installed(context.Context) (map[string]string, error) {
	if f.fail {
		return nil, errors.New("inventory failed")
	}
	return map[string]string{"libze1:amd64": "1"}, nil
}
func (fake) CompareVersions(_ context.Context, a, b string) (int, error) {
	return strings.Compare(a, b), nil
}
func TestCheck(t *testing.T) {
	if r, e := Check(context.Background(), fake{}, map[string]string{"libze1:amd64": "2"}); e != nil || len(r) != 1 || r[0].State != "older" {
		t.Fatal(r, e)
	}
	if _, e := Check(context.Background(), fake{true}, nil); e == nil {
		t.Fatal("inventory failure hidden")
	}
}

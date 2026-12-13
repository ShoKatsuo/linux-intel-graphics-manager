package compute

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"graphicsmanager.local/community/internal/domain/aptplan"
)

// Store only the currently installed vendor archives. Recovery points remain separate.
// The cache is root-owned, is not an APT source, and cannot be populated by the UI.
const vendorCache = recoveryRoot + "/current-compute"

type cachedArchive struct{ Name, Hash string }

func copyArchive(source, dest string) error {
	in, e := os.Open(source)
	if e != nil {
		return e
	}
	defer in.Close()
	out, e := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, in)
	return errors.Join(e, out.Close())
}
func cacheStage(ctx context.Context, dir string, hashes map[string]string, paths []string) (string, error) {
	if e := recoveryDirectory(); e != nil {
		return "", e
	}
	stage, e := os.MkdirTemp(recoveryRoot, ".vendor-")
	if e != nil {
		return "", e
	}
	success := false
	defer func() {
		if !success {
			os.RemoveAll(stage)
		}
	}()
	entries := map[string]cachedArchive{}
	// Reuse still-installed verified archives not replaced in this transaction (e.g. loader).
	if existing, err := readVendorCache(); err == nil {
		installed := db(ctx)
		for key, item := range existing {
			c, err := metadata(ctx, filepath.Join(vendorCache, item.Name))
			if err != nil || installed[c.Package+":"+c.Arch] != c.New || key != c.Spec(c.New) {
				continue
			}
			h, err := digestFile(filepath.Join(vendorCache, item.Name))
			if err != nil || h != item.Hash {
				continue
			}
			if err = copyArchive(filepath.Join(vendorCache, item.Name), filepath.Join(stage, item.Name)); err != nil {
				return "", err
			}
			entries[key] = item
		}
	}
	for _, path := range paths {
		if filepath.Dir(path) != dir {
			continue
		}
		c, err := metadata(ctx, path)
		if err != nil {
			return "", err
		}
		key := c.Spec(c.New)
		h, err := digestFile(path)
		if err != nil || hashes[key] != h {
			return "", errors.New("vendor cache integrity check failed")
		}
		name := c.Package + "_" + c.Arch + ".deb"
		for k, item := range entries {
			if item.Name == name {
				delete(entries, k)
				if err = os.Remove(filepath.Join(stage, name)); err != nil {
					return "", err
				}
			}
		}
		if err = copyArchive(path, filepath.Join(stage, name)); err != nil {
			return "", err
		}
		entries[key] = cachedArchive{Name: name, Hash: h}
	}
	b, e := json.Marshal(entries)
	if e != nil {
		return "", e
	}
	if e = os.WriteFile(filepath.Join(stage, "manifest.json"), b, 0600); e != nil {
		return "", e
	}
	success = true
	return stage, nil
}
func publishVendorCache(stage string) error {
	// The previous bundle has already been captured in the recovery point if it changed.
	if e := os.RemoveAll(vendorCache); e != nil {
		return e
	}
	return os.Rename(stage, vendorCache)
}
func readVendorCache() (map[string]cachedArchive, error) {
	i, e := os.Lstat(vendorCache)
	if e != nil || !i.IsDir() || i.Mode().Perm() != 0700 || i.Sys().(*syscall.Stat_t).Uid != 0 {
		return nil, errors.New("no trusted vendor cache")
	}
	b, e := os.ReadFile(filepath.Join(vendorCache, "manifest.json"))
	if e != nil {
		return nil, e
	}
	var entries map[string]cachedArchive
	if e = json.Unmarshal(b, &entries); e != nil {
		return nil, e
	}
	for _, a := range entries {
		if a.Name == "" || filepath.Base(a.Name) != a.Name || !hashPattern.MatchString(a.Hash) {
			return nil, errors.New("invalid vendor cache")
		}
	}
	return entries, nil
}
func recoverVendorArchive(ctx context.Context, c aptplan.Change, stage string) bool {
	entries, e := readVendorCache()
	if e != nil {
		return false
	}
	item, ok := entries[c.Spec(c.Old)]
	if !ok {
		return false
	}
	path := filepath.Join(vendorCache, item.Name)
	h, e := digestFile(path)
	if e != nil || h != item.Hash {
		return false
	}
	actual, e := metadata(ctx, path)
	if e != nil || actual.Spec(actual.New) != c.Spec(c.Old) {
		return false
	}
	return copyArchive(path, filepath.Join(stage, item.Name)) == nil
}

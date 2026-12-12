package app

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Preserve upstream notices before temporary sources are removed.
func preserveNotices(source, destination string) error {
	count := 0
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		name := strings.ToLower(entry.Name())
		matched := false
		for _, prefix := range []string{"license", "licence", "copying", "copyright", "notice", "patents", "third-party", "third_party", "thirdparty"} {
			if name == prefix || strings.HasPrefix(name, prefix+".") || strings.HasPrefix(name, prefix+"-") || strings.HasPrefix(name, prefix+"_") {
				matched = true
				break
			}
		}
		if !matched || !entry.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, rel)
		if err = mkdir(filepath.Dir(target)); err != nil {
			return err
		}
		if err = copyFile(path, target, 0644); err != nil {
			return err
		}
		count++
		return nil
	})
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("No upstream license or notice files found: " + source)
	}
	return nil
}

// Debian documentation can use relative symlinks shared across packages.
func preserveDebCopyright(root, pkg, destination string) error {
	doc := filepath.Join(root, "usr/share/doc", pkg, "copyright")
	resolved, err := filepath.EvalSymlinks(doc)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(root, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, "../") || filepath.IsAbs(rel) {
		return errors.New("Copyright outside extracted package tree")
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("Invalid package copyright file")
	}
	if err = mkdir(destination); err != nil {
		return err
	}
	return copyFile(resolved, filepath.Join(destination, "copyright"), 0644)
}

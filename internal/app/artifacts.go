package app

import (
	"archive/tar"
	"compress/bzip2"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func fetch(url, h, p string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	req, e := http.NewRequestWithContext(ctx, "GET", url, nil)
	if e != nil {
		return e
	}
	cl := &http.Client{CheckRedirect: func(r *http.Request, v []*http.Request) error {
		if r.URL.Scheme != "https" || len(v) > 10 {
			return errors.New("Redirección no segura")
		}
		return nil
	}}
	resp, e := cl.Do(req)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return errf("Descarga HTTP %d", resp.StatusCode)
	}
	f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	sha := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, sha), io.LimitReader(resp.Body, 1<<30))
	f.Close()
	if e != nil {
		return e
	}
	if n >= 1<<30 || hex.EncodeToString(sha.Sum(nil)) != h {
		return errors.New("SHA-256 no coincide: " + filepath.Base(p))
	}
	return nil
}

// Only accept regular files/directories from pinned upstream source archives.
func untar(p, d string) error {
	f, e := os.Open(p)
	if e != nil {
		return e
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(p, ".gz") {
		g, e := gzip.NewReader(f)
		if e != nil {
			return e
		}
		defer g.Close()
		r = g
	} else if strings.HasSuffix(p, ".bz2") {
		r = bzip2.NewReader(f)
	}
	tr := tar.NewReader(r)
	for {
		h, e := tr.Next()
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return e
		}
		parts := strings.SplitN(h.Name, "/", 2)
		if len(parts) < 2 || parts[1] == "" {
			continue
		}
		rel := filepath.Clean(parts[1])
		if rel == "." {
			continue
		}
		if filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, "../") {
			return errors.New("Ruta insegura en archivo")
		}
		dest := filepath.Join(d, rel)
		switch h.Typeflag {
		case tar.TypeDir:
			if e = mkdir(dest); e != nil {
				return e
			}
		case tar.TypeReg, tar.TypeRegA:
			if e = mkdir(filepath.Dir(dest)); e != nil {
				return e
			}
			o, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, os.FileMode(h.Mode)&0777)
			if e != nil {
				return e
			}
			_, e = io.Copy(o, tr)
			o.Close()
			if e != nil {
				return e
			}
		default:
			return errf("Tipo de archivo no admitido: %s", h.Name)
		}
	}
}

package config

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// Options carries explicit command-line selections. Nil means no override.
type Options struct {
	Path            string
	Language, Level *string
}

func Load(ctx context.Context, opts Options) (Config, error) {
	if err := ctx.Err(); err != nil {
		return Config{}, err
	}
	path := opts.Path
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil || !filepath.IsAbs(dir) {
			return Config{}, ErrRead
		}
		path = filepath.Join(dir, "chalchi", "config.yaml")
	}

	cfg := Defaults()
	data, err := readFile(path)
	switch {
	case err == nil:
		if ctx.Err() != nil {
			return Config{}, ctx.Err()
		}
		cfg, err = decode(data)
	case opts.Path == "" && errors.Is(err, os.ErrNotExist):
		err = nil
	case !errors.Is(err, ErrInvalid):
		err = ErrRead
	}
	if err != nil {
		return Config{}, err
	}
	if ctx.Err() != nil {
		return Config{}, ctx.Err()
	}
	if lang, ok := os.LookupEnv("CHALCHI_LANG"); ok {
		cfg.General.Language = lang
	}
	if level, ok := os.LookupEnv("CHALCHI_LOG_LEVEL"); ok {
		cfg.Logging.Level = level
	}
	if opts.Language != nil {
		cfg.General.Language = *opts.Language
	}
	if opts.Level != nil {
		cfg.Logging.Level = *opts.Level
	}
	return cfg, cfg.validate()
}

func readFile(path string) ([]byte, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, ErrRead
	}
	// Check every ancestor, including when an implicit leaf is missing.
	if err := checkParents(filepath.Dir(path)); err != nil {
		return nil, err
	}
	before, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() || before.Size() > maxBytes {
		return nil, ErrInvalid
	}
	f, err := os.OpenFile(path, os.O_RDONLY|readFlags, 0)
	if err != nil {
		return nil, ErrRead
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(before, opened) {
		return nil, ErrRead
	}
	return io.ReadAll(io.LimitReader(f, maxBytes+1))
}

func checkParents(dir string) error {
	parent := filepath.Dir(dir)
	if parent != dir {
		if err := checkParents(parent); err != nil {
			return err
		}
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return ErrInvalid
	}
	return nil
}

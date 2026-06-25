package cmd

import (
	"fmt"
	"os"
	"path/filepath"
)

func wrap(context string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("go-forge: %s: %w", context, err)
}

func wrapf(context, format string, args ...any) error {
	return fmt.Errorf("go-forge: %s: "+format, append([]any{context}, args...)...)
}

func wrapMsg(context, msg string) error {
	return fmt.Errorf("go-forge: %s: %s", context, msg)
}

func validateOutputDir(dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return wrap("output directory", err)
	}

	info, err := os.Stat(abs)
	if os.IsNotExist(err) {
		if err := os.MkdirAll(abs, 0o755); err != nil {
			return wrap("create output directory", err)
		}
		info, err = os.Stat(abs)
	}
	if err != nil {
		return wrap("output directory", err)
	}
	if !info.IsDir() {
		return wrapf("output directory", "%s is not a directory", abs)
	}

	f, err := os.CreateTemp(abs, ".go-forge-write-*")
	if err != nil {
		return wrap("output directory not writable", err)
	}
	_ = f.Close()
	_ = os.Remove(f.Name())
	return nil
}

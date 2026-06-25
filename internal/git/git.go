package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// IsGitRepo reports whether dir is inside a git repository.
func IsGitRepo(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// InitRepo runs git init in dir.
func InitRepo(dir string) error {
	if IsGitRepo(dir) {
		return nil
	}
	return runGit(dir, "init")
}

// InitialCommit stages all files and creates an initial commit.
func InitialCommit(dir, message string) error {
	if err := runGit(dir, "add", "-A"); err != nil {
		return err
	}
	return runGit(dir,
		"-c", "user.email=go-forge@users.noreply.github.com",
		"-c", "user.name=go-forge",
		"commit", "-m", message,
	)
}

func runGit(dir string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return err
		}
		return fmt.Errorf("%s: %w", msg, err)
	}
	return nil
}

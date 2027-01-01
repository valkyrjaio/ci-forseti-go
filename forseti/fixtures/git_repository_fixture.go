/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package fixtures

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// GitRepositoryFixture is a git repository in a temporary directory, with a copy
// of a valid checkout that a test changes.
type GitRepositoryFixture struct {
	t         *testing.T
	directory string
	root      string
}

// NewGitRepositoryFixture creates the directory of a repository. The copy names
// the directory of the checkout, relative to the root.
func NewGitRepositoryFixture(t *testing.T, copyPath string) *GitRepositoryFixture {
	t.Helper()

	directory := t.TempDir()
	root := filepath.Join(directory, "repository")

	err := os.CopyFS(filepath.Join(root, copyPath), os.DirFS(GetHarnessPath(t, "checkouts/valid")))
	if err != nil {
		t.Fatal(err)
	}

	return &GitRepositoryFixture{t: t, directory: directory, root: root}
}

// GetDirectory returns the directory that holds the repository.
func (r *GitRepositoryFixture) GetDirectory() string {
	return r.directory
}

// GetRoot returns the root of the repository.
func (r *GitRepositoryFixture) GetRoot() string {
	return r.root
}

// GetEnvironment returns an environment with which git reads no configuration of
// the user.
func (r *GitRepositoryFixture) GetEnvironment() []string {
	return []string{"PATH=" + os.Getenv("PATH"), "HOME=" + r.directory}
}

// Initialize makes the root a repository.
func (r *GitRepositoryFixture) Initialize() {
	r.t.Helper()
	r.runGit("init", "--quiet")
}

// Stage stages every change.
func (r *GitRepositoryFixture) Stage() {
	r.t.Helper()
	r.runGit("add", "--all")
}

// Commit commits every file, and returns the revision.
func (r *GitRepositoryFixture) Commit() string {
	r.t.Helper()
	r.Stage()
	r.runGit(
		"-c", "user.name=Forseti",
		"-c", "user.email=forseti@example.com",
		"commit", "--quiet", "--allow-empty", "-m", "Add the vectors",
	)

	return r.runGit("rev-parse", "HEAD")
}

// runGit runs git in the repository, and returns its output.
func (r *GitRepositoryFixture) runGit(arguments ...string) string {
	r.t.Helper()

	//nolint:gosec // The methods of this fixture fix the arguments.
	command := exec.CommandContext(r.t.Context(), "git", append([]string{"-C", r.root}, arguments...)...)
	command.Env = append(r.GetEnvironment(), "GIT_CONFIG_NOSYSTEM=1")

	output, err := command.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %s failed: %s", strings.Join(arguments, " "), output)
	}

	return strings.TrimSpace(string(output))
}

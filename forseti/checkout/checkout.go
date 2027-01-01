/*
 * This file is part of the Valkyrja Forseti package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

// Package checkout reads a checkout of Forseti.
package checkout

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/support"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/throwable/exception"
)

// PathVariable names the environment variable that holds the path of a checkout.
const PathVariable = "VALKYRJA_VECTORS_PATH"

// statusLength is the length of the status that git writes before each path.
const statusLength = 3

type Checkout struct {
	path        string
	environment []string
}

// NewCheckout creates a checkout from the path of a Forseti checkout, and the
// environment that git gets. A nil environment is the one of the process.
func NewCheckout(path string, environment []string) *Checkout {
	return &Checkout{path: path, environment: environment}
}

// NewCheckoutFromEnvironment creates a checkout from the path that an
// environment holds. Each entry has the form `key=value`. A nil environment is
// the one of the process.
func NewCheckoutFromEnvironment(environment []string) (*Checkout, error) {
	path := support.GetVariable(environment, PathVariable)

	if path == "" || !isDirectory(filepath.Join(path, "component")) {
		return nil, exception.NewVectorDefectError(
			"Set " + PathVariable + " to the absolute path of a checkout of Forseti at the pinned revision",
		)
	}

	return NewCheckout(path, environment), nil
}

// GetPath returns the path of the checkout.
func (c *Checkout) GetPath() string {
	return c.path
}

// GetRevision returns the revision of the checkout. It returns an empty text
// where the path is not a git checkout of its own.
func (c *Checkout) GetRevision() (string, error) {
	const message = "Git cannot read the revision of the Forseti checkout"

	topLevel, err := c.runGit("rev-parse", "--show-toplevel")

	// The definition counts each failure of this command as no checkout, a broken
	// configuration included. CI turns that result into a failure.
	if _, isExit := errors.AsType[*exec.ExitError](err); isExit {
		return "", nil
	}

	if err != nil {
		return "", exception.NewVectorFailureError(message)
	}

	// Git also answers inside a directory of another repository, and it then
	// names that repository.
	if !isSamePath(strings.TrimSuffix(topLevel, "\n"), c.path) {
		return "", nil
	}

	revision, err := c.runGit("rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", exception.NewVectorFailureError(message)
	}

	return strings.TrimSuffix(revision, "\n"), nil
}

// GetChanges returns the path of each local change in the checkout, in order.
func (c *Checkout) GetChanges() ([]string, error) {
	status, err := c.runGit(
		"--no-optional-locks",
		"status",
		"--porcelain",
		"-z",
		"--no-renames",
		"--untracked-files=all",
	)
	if err != nil {
		return nil, exception.NewVectorFailureError("Git cannot read the changes of the Forseti checkout")
	}

	changes := []string{}

	// Each entry ends with a NUL, and it holds two letters and a space before the path.
	for entry := range strings.SplitSeq(strings.TrimSuffix(status, "\x00"), "\x00") {
		if len(entry) > statusLength {
			changes = append(changes, entry[statusLength:])
		}
	}

	slices.Sort(changes)

	return changes, nil
}

// runGit runs git in the checkout, and returns its output.
func (c *Checkout) runGit(arguments ...string) (string, error) {
	environment := c.environment
	if environment == nil {
		environment = os.Environ()
	}

	//nolint:gosec // The methods of this type fix the arguments.
	command := exec.CommandContext(context.Background(), "git", append([]string{"-C", c.path}, arguments...)...)

	// A git hook exports GIT_DIR, and git then reads the repository of the hook.
	command.Env = slices.DeleteFunc(slices.Clone(environment), func(entry string) bool {
		return strings.HasPrefix(entry, "GIT_")
	})

	output, err := command.Output()

	return string(output), err
}

// isSamePath reports whether two paths name one directory after each symbolic
// link.
func isSamePath(first string, second string) bool {
	firstInfo, firstErr := os.Stat(first)
	secondInfo, secondErr := os.Stat(second)

	return firstErr == nil && secondErr == nil && os.SameFile(firstInfo, secondInfo)
}

// isDirectory reports whether a path names a directory.
func isDirectory(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.IsDir()
}

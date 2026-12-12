package git

import (
	"os/exec"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// IsRepository reports whether the project is inside a Git working tree.
func (g *Git) IsRepository() bool {
	result, err := g.execute("rev-parse", "--is-inside-work-tree")
	return err == nil && result == "true"
}

// IsClean reports whether the Git working tree is clean.
func (g *Git) IsClean() bool {
	result, err := g.execute(
		"status",
		"--porcelain",
		"--untracked-files=all",
		"--ignore-submodules=none",
	)

	return err == nil && result == ""
}

// HasCommits reports whether the repository has a valid HEAD commit.
func (g *Git) HasCommits() bool {
	cmd := exec.Command(
		g.gitPath,
		"rev-parse",
		"--verify",
		"--quiet",
		"HEAD^{commit}",
	)

	cmd.Dir = string(g.project.RootFolder)

	return cmd.Run() == nil
}

// Add stages all changes within the project folder.
func (g *Git) Add() error {
	_, err := g.execute("add", ".")
	return err
}

// Commit creates a commit unless the last commit has the same message.
func (g *Git) Commit() error {
	message := g.commitMessage()

	if g.HasCommits() {
		lastMessage, err := g.lastCommitMessage()
		if err != nil {
			return err
		}

		if lastMessage == message {
			terminal.Warning(
				"git: commit refused because the last commit has the same message: %s",
				message,
			)

			return errs.ErrGit
		}
	}

	_, err := g.execute(
		"commit",
		"-m",
		message,
	)

	return err
}

// Amend updates the last commit if its message matches the project message.
func (g *Git) Amend() error {
	message, err := g.lastCommitMessage()
	if err != nil {
		return err
	}

	if message != g.commitMessage() {
		terminal.Warning(
			"git: amend refused because the last commit has a different message: %s",
			message,
		)

		return errs.ErrGit
	}

	_, err = g.execute(
		"commit",
		"--amend",
		"--no-edit",
	)

	return err
}

// lastCommitMessage returns the full message of the last commit.
func (g *Git) lastCommitMessage() (string, error) {
	return g.execute(
		"log",
		"-1",
		"--format=%B",
	)
}

// commitMessage returns the predefined project commit message.
func (g *Git) commitMessage() string {
	return "Add Project: " + g.project.Title
}

// execute runs a Git command in the project root folder,
// reporting execution failures as warnings.
func (g *Git) execute(args ...string) (string, error) {
	cmd := exec.Command(g.gitPath, args...)
	cmd.Dir = string(g.project.RootFolder)

	if len(args) > 0 && args[0] == "commit" {
		terminal.Debug("%s", cmd.String())
	}

	output, err := cmd.CombinedOutput()
	result := strings.TrimSpace(string(output))

	if err != nil {
		terminal.Warning(
			"git %s: %s",
			strings.Join(args, " "),
			err,
		)

		if result != "" {
			terminal.Warning(result)
		}

		return "", errs.ErrGit
	}

	return result, nil
}

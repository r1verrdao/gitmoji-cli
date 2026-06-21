package git

import (
	"fmt"
	"os/exec"
	"strings"
)

// CommitResult holds the result of a commit operation.
type CommitResult struct {
	Command string
	Output  string
	Err     error
	DryRun  bool
}

// BuildMessage constructs the final commit message string.
// Format: <emoji> <type>(<scope>): <message>
// If scope is empty: <emoji> <type>: <message>
func BuildMessage(emoji, commitType, scope, message string) string {
	if scope != "" {
		return fmt.Sprintf("%s %s(%s): %s", emoji, commitType, scope, message)
	}
	return fmt.Sprintf("%s %s: %s", emoji, commitType, message)
}

// Commit runs git commit with the given message.
// If dryRun is true, it only prints the command without executing.
func Commit(message string, dryRun bool) CommitResult {
	cmd := fmt.Sprintf(`git commit -m %q`, message)

	if dryRun {
		return CommitResult{
			Command: cmd,
			Output:  "",
			Err:     nil,
			DryRun:  true,
		}
	}

	out, err := exec.Command("git", "commit", "-m", message).CombinedOutput()
	return CommitResult{
		Command: cmd,
		Output:  strings.TrimSpace(string(out)),
		Err:     err,
		DryRun:  false,
	}
}

// HasStagedChanges returns true if there are staged (indexed) changes.
func HasStagedChanges() bool {
	out, err := exec.Command("git", "diff", "--cached", "--name-only").Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) != ""
}

// IsGitRepo returns true if the current directory is inside a Git repo.
func IsGitRepo() bool {
	err := exec.Command("git", "rev-parse", "--git-dir").Run()
	return err == nil
}

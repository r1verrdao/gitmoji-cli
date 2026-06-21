package cmd

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/gitmoji-cli/internal/git"
	"github.com/local/gitmoji-cli/internal/tui"
	"github.com/spf13/cobra"
)

var dryRun bool

var rootCmd = &cobra.Command{
	Use:   "gitmoji",
	Short: "🌟 Interactive gitmoji commit message builder",
	Long: `
  ██████╗ ██╗████████╗███╗   ███╗ ██████╗      ██╗██╗
 ██╔════╝ ██║╚══██╔══╝████╗ ████║██╔═══██╗     ██║██║
 ██║  ███╗██║   ██║   ██╔████╔██║██║   ██║     ██║██║
 ██║   ██║██║   ██║   ██║╚██╔╝██║██║   ██║██   ██║██║
 ╚██████╔╝██║   ██║   ██║ ╚═╝ ██║╚██████╔╝╚█████╔╝██║
  ╚═════╝ ╚═╝   ╚═╝   ╚═╝     ╚═╝ ╚═════╝  ╚════╝ ╚═╝

An interactive TUI for crafting beautiful gitmoji commit messages.
Format: <emoji> <type>(<scope>): <message>

Use --dry-run to preview the git commit command without executing it.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Check we're in a git repo
		if !git.IsGitRepo() {
			fmt.Fprintln(os.Stderr, "❌ Not a git repository. Please run inside a git project.")
			os.Exit(1)
		}

		// Check for staged changes (warn but don't block)
		if !git.HasStagedChanges() && !dryRun {
			fmt.Fprintln(os.Stderr, "⚠️  No staged changes detected. Run 'git add' to stage files first.")
			fmt.Fprintln(os.Stderr, "   (Continuing anyway — you can still compose the message)")
			fmt.Fprintln(os.Stderr)
		}

		// Launch TUI
		m := tui.New(dryRun)
		p := tea.NewProgram(m, tea.WithAltScreen())

		finalModel, err := p.Run()
		if err != nil {
			return fmt.Errorf("TUI error: %w", err)
		}

		// Print dry-run command to stdout after TUI exits if needed
		if final, ok := finalModel.(tui.Model); ok {
			_ = final // result already handled inside TUI view
		}

		return nil
	},
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Print the git commit command without executing it")
}

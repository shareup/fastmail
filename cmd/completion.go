package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion scripts",
	Long: `Generate shell completion scripts for fastmail.

To load completions:

Bash:
  $ source <(fastmail completion bash)

  # To load completions for each session, execute once:
  # Linux:
  $ fastmail completion bash > /etc/bash_completion.d/fastmail
  # macOS:
  $ fastmail completion bash > $(brew --prefix)/etc/bash_completion.d/fastmail

Zsh:
  # If shell completion is not already enabled in your environment,
  # you will need to enable it. You can execute the following once:
  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  # To load completions for each session, execute once:
  $ fastmail completion zsh > "${fpath[1]}/_fastmail"

  # You will need to start a new shell for this setup to take effect.

Fish:
  $ fastmail completion fish | source

  # To load completions for each session, execute once:
  $ fastmail completion fish > ~/.config/fish/completions/fastmail.fish

PowerShell:
  PS> fastmail completion powershell | Out-String | Invoke-Expression

  # To load completions for every new session, run:
  PS> fastmail completion powershell > fastmail.ps1
  # and source this file from your PowerShell profile.
`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.ExactValidArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		switch args[0] {
		case "bash":
			return rootCmd.GenBashCompletion(os.Stdout)
		case "zsh":
			return rootCmd.GenZshCompletion(os.Stdout)
		case "fish":
			return rootCmd.GenFishCompletion(os.Stdout, true)
		case "powershell":
			return rootCmd.GenPowerShellCompletionWithDesc(os.Stdout)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(completionCmd)
}

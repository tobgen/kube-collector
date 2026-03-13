package cmd

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"github.com/tobgen/kube-collector/internal/collector"
	"github.com/tobgen/kube-collector/internal/config"
	"github.com/tobgen/kube-collector/internal/ui"
)

// Version is set from main.go via ldflags.
var Version = "dev"

var flags config.Flags

var rootCmd = &cobra.Command{
	Use:     "kube-collector",
	Short:   "Collect and display Kubernetes cluster information",
	Long:    "A TUI tool that connects to Kubernetes clusters and displays version, node, Helm, and workload information.",
	Version: Version,
	RunE:    run,
}

func init() {
	rootCmd.Flags().StringSliceVar(&flags.Contexts, "context", nil, "Kubernetes context(s) to use (can be specified multiple times)")
	rootCmd.Flags().BoolVar(&flags.AllContexts, "all-contexts", false, "Use all contexts from kubeconfig")
	rootCmd.Flags().StringVar(&flags.ConfigFile, "config", "", "Path to config file (default: ~/.kube-collector.yaml)")
	rootCmd.Flags().BoolVar(&flags.Debug, "debug", false, "Write diagnostic info to kube-collector-debug.log")
	rootCmd.Flags().BoolVar(&flags.NoHelmSDK, "no-helm-sdk", false, "Disable Helm SDK and use label-based discovery only (no secrets RBAC needed)")
}

func Execute() error {
	rootCmd.Version = Version
	return rootCmd.Execute()
}

func run(cmd *cobra.Command, args []string) error {
	if flags.Debug {
		if err := collector.EnableDebugLog("kube-collector-debug.log"); err != nil {
			return fmt.Errorf("enabling debug log: %w", err)
		}
		fmt.Println("Debug logging enabled → kube-collector-debug.log")
	}

	cfg, err := config.Load(flags)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	if len(cfg.Resolved) == 0 {
		return fmt.Errorf("no kubernetes contexts found — use --context, --all-contexts, or configure ~/.kube-collector.yaml")
	}

	orch := collector.NewOrchestrator()
	orch.NoHelmSDK = cfg.NoHelmSDK

	model := ui.NewModel(cfg, orch, Version)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("running TUI: %w", err)
	}
	return nil
}

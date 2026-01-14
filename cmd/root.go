package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/narkaTee/go-ai-agent/internal/agent"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "agent",
	Short: "AI coding agent powered by Claude",
	Long: `An interactive CLI coding agent that uses Claude with tool calling.
The agent can read, write, and list files to help you with coding tasks.`,
	RunE: runAgent,
}

func runAgent(cmd *cobra.Command, args []string) error {
	// Get API key from environment
	apiKey := os.Getenv("MY_AGENT_ANTHROPIC_API_KEY")
	if apiKey == "" {
		return fmt.Errorf("MY_AGENT_ANTHROPIC_API_KEY environment variable is required")
	}

	// Create configuration
	config := agent.DefaultConfig()
	config.APIKey = apiKey

	// Get working directory
	workingDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}
	config.WorkingDir = workingDir

	// Create agent
	ag, err := agent.NewAgent(config)
	if err != nil {
		return fmt.Errorf("failed to create agent: %w", err)
	}
	defer ag.Close() // Ensure log file is closed

	// Create context with cancellation for Ctrl+C handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signal (Ctrl+C)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\n\nShutting down...")
		ag.Close() // Close log file before exit
		cancel()
		os.Exit(0)
	}()

	// Run interactive mode
	return ag.RunInteractive(ctx)
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

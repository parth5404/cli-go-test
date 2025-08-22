package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "todo",
	Short: "A simple CLI To-Do app",
	Long:  `Manage your tasks directly from the terminal using commands.`,
}

// Execute runs the CLI
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	// Ab yaha Run assign karenge (circular dependency se bachne ke liye)
	rootCmd.Run = func(cmd *cobra.Command, args []string) {
		startInteractiveMode()
	}
}

// Interactive loop
func startInteractiveMode() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("📝 Interactive To-Do CLI (type 'help' for commands, 'exit' to quit)")

	for {
		fmt.Print(">>> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "exit" {
			fmt.Println("👋 Exiting interactive mode")
			return
		}

		if input == "help" {
			fmt.Println("Commands: add <task>, list, done <index>, exit")
			continue
		}

		// Cobra ko simulate karna
		args := strings.Split(input, " ")
		cmd := rootCmd
		cmd.SetArgs(args)
		if err := cmd.Execute(); err != nil {
			fmt.Println("❌", err)
		}
	}
}

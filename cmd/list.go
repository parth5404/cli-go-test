package cmd

import (
	"fmt"
	"cli-test/utils"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Run: func(cmd *cobra.Command, args []string) {
		tasks := utils.LoadTasks()
		if len(tasks) == 0 {
			fmt.Println("📭 No tasks found!")
			return
		}
		fmt.Println("📝 Your Tasks:")
		for i, t := range tasks {
			status := "❌"
			if t.Done {
				status = "✅"
			}
			fmt.Printf("%d. %s [%s]\n", i+1, t.Name, status)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

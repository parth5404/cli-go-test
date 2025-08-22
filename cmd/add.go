package cmd

import (
	"cli-test/utils"
	"fmt"

	"github.com/spf13/cobra"
)


// Add Command
var addCmd = &cobra.Command{
	Use:   "add [task]",
	Short: "Add a new task",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var taskarr []utils.Task
		for i := 0; i < len(args); i++ {
			taskarr = append(taskarr, utils.Task{Name: args[i], Done: false})
		}
		tasks := utils.LoadTasks()
		tasks = append(tasks, taskarr...)
		utils.SaveTasks(tasks)
		for _, task := range taskarr {
			fmt.Println("✅ Task added:", task.Name)
		}
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}




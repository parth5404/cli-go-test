package cmd

import (
	"cli-test/utils"
	"fmt"
	"github.com/spf13/cobra"
)

var clearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Sher",
	Args:  cobra.ExactArgs(0),
	Run: func(cmd *cobra.Command, args []string) {
		// task := utils.Task{Name: args[0], Done: false}
		// tasks := utils.LoadTasks()
		// tasks = append(tasks, task)
		// utils.SaveTasks(tasks)
		utils.ClearAll()
		fmt.Println("Clear All")
	},
}


func init() {
	rootCmd.AddCommand(clearCmd)
}

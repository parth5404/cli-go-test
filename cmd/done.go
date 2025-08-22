package cmd

import (
	"fmt"
	"strconv"
	"cli-test/utils"
	"github.com/spf13/cobra"
)

var doneCmd = &cobra.Command{
	Use:   "done [index]",
	Short: "Mark a task as done",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		index, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println("❌ Invalid index")
			return
		}

		tasks := utils.LoadTasks()
		if index < 1 || index > len(tasks) {
			fmt.Println("❌ Task index out of range")
			return
		}

		tasks[index-1].Done = true
		utils.SaveTasks(tasks)
		fmt.Println("✅ Marked as done:", tasks[index-1].Name)
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
}

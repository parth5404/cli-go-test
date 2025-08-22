package cmd

import (
	"cli-test/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var (
	usePro   bool
	useFlash bool
)

// Ai Command
var aiCmd = &cobra.Command{
	Use:   "gemini [prompt]",
	Short: "Ai ChatBot Gemini",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		model := "flash"
		if usePro {
			model = "pro"
		} else if useFlash {
			model = "flash"
		}
		prompt := ""
		for i := 0; i < len(args); i++ {
			prompt = prompt + " " + args[i]
		}

		fmt.Println("Model selected:", model)
		fmt.Println("Prompt:", prompt)
ch := make(chan string)

go func() {
    result := utils.Ai(prompt, model)
    ch <- result
    close(ch)
}()

for msg := range ch {
    fmt.Println(msg) // jaise hi aaye print karo
}


	},
}

func init() {
	
	aiCmd.Flags().BoolVar(&usePro, "pro", false, "Use Gemini Pro model")
	aiCmd.Flags().BoolVar(&useFlash, "flash", false, "Use Gemini Flash model")

	rootCmd.AddCommand(aiCmd)
}

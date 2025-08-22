package utils

import (
	"context"
	"fmt"
	"log"
	"os"    
	"google.golang.org/genai"
)

func Ai(prompt string, model string) string{
    ctx := context.Background()
    client, err := genai.NewClient(ctx, &genai.ClientConfig{
        APIKey:  os.Getenv("GEMINI_API_KEY"),
        Backend: genai.BackendGeminiAPI,
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(fmt.Sprintf("gemini-2.5-%v",model),prompt)
    result, err := client.Models.GenerateContent(
        ctx,
        fmt.Sprintf("gemini-2.5-%v",model),
        genai.Text(prompt),
        nil,
    )
    if err != nil {
        log.Fatal(err)
    }
    return result.Text()
}
// Minimal hosted example. See README.md for environment setup.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/mozilla-ai/otari-sdk-go/otari"
)

func main() {
	model := os.Getenv("OTARI_MODEL")
	if model == "" {
		log.Fatal("OTARI_MODEL is required: copy a selector from the Models page")
	}
	client, err := otari.New(otari.WithPlatformMode())
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	maxTokens := 12
	resp, err := client.Completion(ctx, otari.CompletionParams{
		Model:     model,
		Messages:  []otari.Message{{Role: otari.RoleUser, Content: "Say hello briefly."}},
		MaxTokens: &maxTokens,
	})
	if err != nil {
		log.Fatal(err)
	}
	if len(resp.Choices) == 0 {
		log.Fatal("gateway returned no choices")
	}
	fmt.Println(resp.Choices[0].Message.ContentString())
}

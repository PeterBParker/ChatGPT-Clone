package main

import (
	"context"
	"fmt"
	_ "github.com/joho/godotenv/autoload"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/cmd/launcher/adk"
	"google.golang.org/adk/cmd/launcher/full"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/adk/server/restapi/services"
	"google.golang.org/adk/tool"
	"google.golang.org/adk/tool/geminitool"
	"google.golang.org/genai"
	"log/slog"
	"os"
)

func main() {
	// Create the main context that cancels on interrupt signal
	ctx := context.Background()

	model, err := gemini.NewModel(ctx, "gemini-2.5-flash", &genai.ClientConfig{
		APIKey: os.Getenv("GOOGLE_API_KEY"),
	})
	if err != nil {
		slog.Error("Failed to create Gemini model", "error", err)
		return
	}

	agent, err := llmagent.New(llmagent.Config{
		Name:        "Chatbot Agent",
		Model:       model,
		Instruction: "You are a computer scientist expert tutor helping students prepare for technical interviews at top tech companies focusing on the technical interview questions.",
		Description: "Helps students prepare for technical interviews.",
		Tools: []tool.Tool{
			geminitool.GoogleSearch{},
		},
	})

	if err != nil {
		slog.Error("Failed to create an LLM agent", "error", err)
		return
	}

	config := &adk.Config{
		AgentLoader: services.NewSingleAgentLoader(agent),
	}

	l := full.NewLauncher()

	fmt.Println("Chatbot is running. Type your messages below:")

	err = l.Execute(ctx, config, os.Args[1:])
	if err != nil {
		slog.Error("Failed to execute launcher", "error", err)
	}
}

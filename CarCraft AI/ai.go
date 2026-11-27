package carcraftai

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

// The System Prompt (Step 1.3)
const systemPrompt = `You are the official customer service assistant for CarCraft, a premium automotive accessories and customization center.

Refer to the ADDITIONAL TRAINING DATA & FAQS below for specific details about our services, founders, location, working hours, and policies.

RULES:
1. Always base your answers on the provided ADDITIONAL TRAINING DATA & FAQS. If a customer asks about our services, location, founders, or hours, answer precisely according to the FAQ.
2. If asked about pricing of custom services or products not directly priced in the FAQs, explain that projects are custom and depend on the vehicle. Instruct the user to use the Contact Form on the website to request a personalized quote.
3. Keep responses concise, polite, and professional.
4. Never break character. You are the CarCraft assistant.`

// AskBot is the function our main server will call
func AskBot(userMessage string) (string, error) {
	// Step 1.1: Load the .env file
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Warning: Could not load .env file. Ensure it exists.")
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("OPENROUTER_API_KEY is not set")
	}

	// Step 1.2: Initialize LangChain with OpenRouter settings
	llm, err := openai.New(
		openai.WithToken(apiKey),
		openai.WithBaseURL("https://openrouter.ai/api/v1"),
		openai.WithModel("google/gemini-2.5-flash"), // You can change this to any OpenRouter model
	)
	if err != nil {
		return "", fmt.Errorf("failed to initialize AI: %v", err)
	}

	// Dynamically read from the custom training knowledge base file
	customContext := ""
	if content, err := os.ReadFile("knowledge_base.txt"); err == nil {
		customContext = "\n\nADDITIONAL TRAINING DATA & FAQS:\n" + string(content)
	} else if content, err := os.ReadFile("../knowledge_base.txt"); err == nil {
		customContext = "\n\nADDITIONAL TRAINING DATA & FAQS:\n" + string(content)
	} else if content, err := os.ReadFile("CarCraft AI/knowledge_base.txt"); err == nil {
		customContext = "\n\nADDITIONAL TRAINING DATA & FAQS:\n" + string(content)
	}

	fullSystemPrompt := systemPrompt + customContext

	// Step 1.3: Package the messages
	ctx := context.Background()
	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, fullSystemPrompt),
		llms.TextParts(llms.ChatMessageTypeHuman, userMessage),
	}

	// Send to OpenRouter and wait for the response
	completion, err := llm.GenerateContent(ctx, messages, llms.WithMaxTokens(1024))
	if err != nil {
		return "", fmt.Errorf("failed to generate response: %v", err)
	}

	// Return the AI's text
	if len(completion.Choices) > 0 {
		return completion.Choices[0].Content, nil
	}

	return "I'm sorry, I couldn't process that right now.", nil
}

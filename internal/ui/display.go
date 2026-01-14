package ui

import (
	"encoding/json"
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

var (
	assistantStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Bold(true)
	toolStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	errorStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	welcomeStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Bold(true)
)

// PrintWelcome prints the welcome message
func PrintWelcome() {
	welcome := welcomeStyle.Render("🤖 AI Agent ready. Type your message (Ctrl+C to exit)")
	fmt.Println(welcome)
}

// PrintAssistantMessage prints a message from the assistant
func PrintAssistantMessage(text string) {
	fmt.Println(assistantStyle.Render("\nAssistant:"), text)
}

// PrintToolExecution prints information about a tool being executed
func PrintToolExecution(toolName string, input map[string]interface{}) {
	inputJSON, err := json.Marshal(input)
	if err != nil {
		inputJSON = []byte("{}")
	}

	message := fmt.Sprintf("[Tool: %s] %s", toolName, string(inputJSON))
	fmt.Println(toolStyle.Render(message))
}

// PrintError prints an error message
func PrintError(err error) {
	fmt.Println(errorStyle.Render("Error:"), err.Error())
}

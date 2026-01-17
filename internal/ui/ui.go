package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
)

var (
	headerColor  = color.New(color.FgCyan, color.Bold)
	successColor = color.New(color.FgGreen)
	errorColor   = color.New(color.FgRed)
	warningColor = color.New(color.FgYellow)
	infoColor    = color.New(color.FgBlue)
	stepColor    = color.New(color.FgMagenta)
)

// PrintHeader prints a formatted header
func PrintHeader(text string) {
	fmt.Println()
	headerColor.Printf("=== %s ===\n", text)
	fmt.Println()
}

// PrintSuccess prints a success message
func PrintSuccess(text string) {
	successColor.Printf("✓ %s\n", text)
}

// PrintError prints an error message
func PrintError(text string) {
	errorColor.Printf("✗ %s\n", text)
}

// PrintWarning prints a warning message
func PrintWarning(text string) {
	warningColor.Printf("⚠ %s\n", text)
}

// PrintInfo prints an info message
func PrintInfo(text string) {
	infoColor.Printf("ℹ %s\n", text)
}

// PrintStep prints a step message
func PrintStep(text string) {
	stepColor.Printf("→ %s\n", text)
}

// PromptString prompts for a string input with a default value
func PromptString(prompt, defaultValue string) (string, error) {
	if defaultValue != "" {
		fmt.Printf("%s [%s]: ", prompt, defaultValue)
	} else {
		fmt.Printf("%s: ", prompt)
	}
	
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	
	input = strings.TrimSpace(input)
	if input == "" && defaultValue != "" {
		return defaultValue, nil
	}
	
	return input, nil
}

// PromptConfirm prompts for a yes/no confirmation
func PromptConfirm(prompt string) (bool, error) {
	fmt.Printf("%s [y/N]: ", prompt)
	
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return false, err
	}
	
	input = strings.TrimSpace(strings.ToLower(input))
	return input == "y" || input == "yes", nil
}

// PromptSelect prompts for selection from a list of options
func PromptSelect(prompt string, options []string) (string, error) {
	fmt.Printf("%s:\n", prompt)
	for i, option := range options {
		fmt.Printf("  %d) %s\n", i+1, option)
	}
	fmt.Print("Select option: ")
	
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	
	input = strings.TrimSpace(input)
	
	// Try to parse as number
	for i, option := range options {
		if input == fmt.Sprintf("%d", i+1) {
			return option, nil
		}
	}
	
	// Try to match by name
	for _, option := range options {
		if strings.EqualFold(input, option) {
			return option, nil
		}
	}
	
	return "", fmt.Errorf("invalid selection: %s", input)
}
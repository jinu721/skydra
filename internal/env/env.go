package env

import (
	"fmt"
	"strings"

	"github.com/skydra/skydra/internal/config"
)

// Manager handles environment variable operations
type Manager struct {
	projectConfig *config.ProjectConfig
	authConfig    *config.AuthConfig
}

// New creates a new environment manager
func New(projectConfig *config.ProjectConfig, authConfig *config.AuthConfig) *Manager {
	return &Manager{
		projectConfig: projectConfig,
		authConfig:    authConfig,
	}
}

// Set sets an environment variable locally
func (m *Manager) Set(key, value string) error {
	// Load existing environment variables
	envVars, err := config.LoadEnvVars()
	if err != nil {
		envVars = make(map[string]string)
	}
	
	// Set the new variable
	envVars[key] = value
	
	// Save back to file
	return config.SaveEnvVars(envVars)
}

// Remove removes an environment variable
func (m *Manager) Remove(key string) error {
	// Load existing environment variables
	envVars, err := config.LoadEnvVars()
	if err != nil {
		return fmt.Errorf("no environment variables found")
	}
	
	// Remove the variable
	delete(envVars, key)
	
	// Save back to file
	return config.SaveEnvVars(envVars)
}

// SyncToGitHub syncs environment variables to GitHub Secrets
func (m *Manager) SyncToGitHub() error {
	// Load environment variables
	_, err := config.LoadEnvVars()
	if err != nil {
		return fmt.Errorf("no environment variables to sync")
	}
	
	// TODO: Implement GitHub Secrets API calls
	// This would use the GitHub client to set repository secrets
	
	return nil
}

// SyncToVercel syncs environment variables to Vercel
func (m *Manager) SyncToVercel() error {
	// Load environment variables
	_, err := config.LoadEnvVars()
	if err != nil {
		return fmt.Errorf("no environment variables to sync")
	}
	
	// TODO: Implement Vercel environment variables API calls
	// This would use the Vercel client to set project environment variables
	
	return nil
}

// SyncToAWS syncs environment variables to AWS
func (m *Manager) SyncToAWS() error {
	// Load environment variables
	_, err := config.LoadEnvVars()
	if err != nil {
		return fmt.Errorf("no environment variables to sync")
	}
	
	// TODO: Implement AWS environment variables sync
	// This could use AWS Systems Manager Parameter Store or ECS task definition updates
	
	return nil
}

// ParseKeyValue parses a KEY=VALUE string
func ParseKeyValue(input string) (string, string, error) {
	parts := strings.SplitN(input, "=", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid format, expected KEY=VALUE")
	}
	
	key := strings.TrimSpace(parts[0])
	value := strings.TrimSpace(parts[1])
	
	if key == "" {
		return "", "", fmt.Errorf("key cannot be empty")
	}
	
	return key, value, nil
}

// MaskValue masks sensitive values for display
func MaskValue(value string) string {
	if len(value) <= 8 {
		return strings.Repeat("*", len(value))
	}
	
	// Show first 2 and last 2 characters
	return value[:2] + strings.Repeat("*", len(value)-4) + value[len(value)-2:]
}
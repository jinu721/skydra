package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// ProjectConfig represents the project configuration
type ProjectConfig struct {
	Name     string `yaml:"name"`
	Frontend struct {
		Path     string `yaml:"path"`
		Platform string `yaml:"platform"`
	} `yaml:"frontend"`
	Backend struct {
		Path     string `yaml:"path"`
		Platform string `yaml:"platform"`
		Port     string `yaml:"port"`
	} `yaml:"backend"`
}

// AuthConfig represents authentication configuration
type AuthConfig struct {
	GitHub struct {
		Token string `yaml:"token"`
	} `yaml:"github"`
	Vercel struct {
		Token string `yaml:"token"`
	} `yaml:"vercel"`
	AWS struct {
		AccessKeyID     string `yaml:"access_key_id"`
		SecretAccessKey string `yaml:"secret_access_key"`
		Region          string `yaml:"region"`
	} `yaml:"aws"`
}

// DeploymentInfo represents current deployment information
type DeploymentInfo struct {
	FrontendURL string `yaml:"frontend_url"`
	BackendURL  string `yaml:"backend_url"`
}

var (
	configDir      = ".skydra"
	projectFile    = "config.yaml"
	authFile       = "auth.yaml"
	deploymentFile = "deployment.yaml"
	envFile        = "env.yaml"
)

// InitConfig initializes the configuration system
func InitConfig() {
	// Create user config directory if it doesn't exist
	userConfigDir, err := getUserConfigDir()
	if err == nil {
		os.MkdirAll(userConfigDir, 0755)
	}
}

// SaveProjectConfig saves project configuration to .skydra/config.yaml
func SaveProjectConfig(config *ProjectConfig) error {
	return saveYAMLFile(filepath.Join(configDir, projectFile), config)
}

// LoadProjectConfig loads project configuration from .skydra/config.yaml
func LoadProjectConfig() (*ProjectConfig, error) {
	var config ProjectConfig
	err := loadYAMLFile(filepath.Join(configDir, projectFile), &config)
	return &config, err
}

// SaveAuthConfig saves authentication configuration to user config directory
func SaveAuthConfig(config *AuthConfig) error {
	userConfigDir, err := getUserConfigDir()
	if err != nil {
		return err
	}
	return saveYAMLFile(filepath.Join(userConfigDir, authFile), config)
}

// LoadAuthConfig loads authentication configuration from user config directory
func LoadAuthConfig() (*AuthConfig, error) {
	userConfigDir, err := getUserConfigDir()
	if err != nil {
		return nil, err
	}
	
	var config AuthConfig
	err = loadYAMLFile(filepath.Join(userConfigDir, authFile), &config)
	return &config, err
}

// SaveDeploymentInfo saves deployment information
func SaveDeploymentInfo(info *DeploymentInfo) error {
	return saveYAMLFile(filepath.Join(configDir, deploymentFile), info)
}

// LoadDeploymentInfo loads deployment information
func LoadDeploymentInfo() (*DeploymentInfo, error) {
	var info DeploymentInfo
	err := loadYAMLFile(filepath.Join(configDir, deploymentFile), &info)
	return &info, err
}

// RemoveDeploymentInfo removes deployment information file
func RemoveDeploymentInfo() error {
	return os.Remove(filepath.Join(configDir, deploymentFile))
}

// SaveEnvVars saves environment variables
func SaveEnvVars(envVars map[string]string) error {
	return saveYAMLFile(filepath.Join(configDir, envFile), envVars)
}

// LoadEnvVars loads environment variables
func LoadEnvVars() (map[string]string, error) {
	var envVars map[string]string
	err := loadYAMLFile(filepath.Join(configDir, envFile), &envVars)
	return envVars, err
}

// Helper functions

func getUserConfigDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, ".skydra"), nil
}

func saveYAMLFile(path string, data interface{}) error {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	
	// Marshal to YAML
	yamlData, err := yaml.Marshal(data)
	if err != nil {
		return err
	}
	
	// Write file
	return os.WriteFile(path, yamlData, 0600)
}

func loadYAMLFile(path string, data interface{}) error {
	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return fmt.Errorf("configuration file not found: %s", path)
	}
	
	// Read file
	yamlData, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	
	// Unmarshal YAML
	return yaml.Unmarshal(yamlData, data)
}
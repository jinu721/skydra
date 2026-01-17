package deployer

import (
	"fmt"

	"github.com/skydra/skydra/internal/config"
	"github.com/skydra/skydra/internal/platforms/aws"
	"github.com/skydra/skydra/internal/platforms/github"
	"github.com/skydra/skydra/internal/platforms/vercel"
)

// Deployer orchestrates deployments across platforms
type Deployer struct {
	projectConfig *config.ProjectConfig
	authConfig    *config.AuthConfig
	
	githubClient *github.Client
	vercelClient *vercel.Client
	awsClient    *aws.Client
}

// New creates a new deployer instance
func New(projectConfig *config.ProjectConfig, authConfig *config.AuthConfig) *Deployer {
	return &Deployer{
		projectConfig: projectConfig,
		authConfig:    authConfig,
		githubClient:  github.New(authConfig.GitHub.Token),
		vercelClient:  vercel.New(authConfig.Vercel.Token),
		awsClient:     aws.New(&aws.AWSConfig{
			AccessKeyID:     authConfig.AWS.AccessKeyID,
			SecretAccessKey: authConfig.AWS.SecretAccessKey,
			Region:          authConfig.AWS.Region,
		}),
	}
}

// DeployBackend deploys the backend to AWS
func (d *Deployer) DeployBackend() (string, error) {
	// Ensure GitHub repository exists and is up to date
	if err := d.ensureGitHubRepo(); err != nil {
		return "", fmt.Errorf("failed to setup GitHub repository: %w", err)
	}
	
	// Deploy to AWS
	backendURL, err := d.awsClient.DeployBackend(d.projectConfig)
	if err != nil {
		return "", fmt.Errorf("AWS deployment failed: %w", err)
	}
	
	return backendURL, nil
}

// DeployFrontend deploys the frontend to Vercel
func (d *Deployer) DeployFrontend(backendURL string) (string, error) {
	// Ensure GitHub repository exists and is up to date
	if err := d.ensureGitHubRepo(); err != nil {
		return "", fmt.Errorf("failed to setup GitHub repository: %w", err)
	}
	
	// Deploy to Vercel with backend URL as environment variable
	frontendURL, err := d.vercelClient.DeployFrontend(d.projectConfig, backendURL)
	if err != nil {
		return "", fmt.Errorf("Vercel deployment failed: %w", err)
	}
	
	return frontendURL, nil
}

// DestroyBackend destroys backend resources
func (d *Deployer) DestroyBackend() error {
	return d.awsClient.DestroyBackend(d.projectConfig)
}

// DestroyFrontend destroys frontend resources
func (d *Deployer) DestroyFrontend() error {
	return d.vercelClient.DestroyFrontend(d.projectConfig)
}

// ensureGitHubRepo ensures the GitHub repository exists and is up to date
func (d *Deployer) ensureGitHubRepo() error {
	// Check if git repository exists locally
	if !d.githubClient.IsGitRepo() {
		return fmt.Errorf("not a git repository. Run 'git init' first")
	}
	
	// Check if GitHub repository exists
	exists, err := d.githubClient.RepositoryExists(d.projectConfig.Name)
	if err != nil {
		return fmt.Errorf("failed to check GitHub repository: %w", err)
	}
	
	if !exists {
		// Create GitHub repository
		if err := d.githubClient.CreateRepository(d.projectConfig.Name); err != nil {
			return fmt.Errorf("failed to create GitHub repository: %w", err)
		}
	}
	
	// Push code to GitHub
	if err := d.githubClient.PushCode(d.projectConfig.Name); err != nil {
		return fmt.Errorf("failed to push code to GitHub: %w", err)
	}
	
	return nil
}
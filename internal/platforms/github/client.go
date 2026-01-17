package github

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/google/go-github/v57/github"
	"golang.org/x/oauth2"
)

// Client wraps GitHub API operations
type Client struct {
	client *github.Client
	token  string
}

// New creates a new GitHub client
func New(token string) *Client {
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(context.Background(), ts)
	
	return &Client{
		client: github.NewClient(tc),
		token:  token,
	}
}

// IsGitRepo checks if the current directory is a git repository
func (c *Client) IsGitRepo() bool {
	_, err := os.Stat(".git")
	return err == nil
}

// RepositoryExists checks if a GitHub repository exists
func (c *Client) RepositoryExists(name string) (bool, error) {
	user, _, err := c.client.Users.Get(context.Background(), "")
	if err != nil {
		return false, err
	}
	
	_, resp, err := c.client.Repositories.Get(context.Background(), *user.Login, name)
	if err != nil {
		if resp != nil && resp.StatusCode == 404 {
			return false, nil
		}
		return false, err
	}
	
	return true, nil
}

// CreateRepository creates a new GitHub repository
func (c *Client) CreateRepository(name string) error {
	repo := &github.Repository{
		Name:        github.String(name),
		Description: github.String("Deployed with Skydra"),
		Private:     github.Bool(false),
	}
	
	_, _, err := c.client.Repositories.Create(context.Background(), "", repo)
	if err != nil {
		return fmt.Errorf("failed to create repository: %w", err)
	}
	
	// Add remote if it doesn't exist
	user, _, err := c.client.Users.Get(context.Background(), "")
	if err != nil {
		return err
	}
	
	remoteURL := fmt.Sprintf("https://github.com/%s/%s.git", *user.Login, name)
	
	// Check if remote already exists
	cmd := exec.Command("git", "remote", "get-url", "origin")
	if err := cmd.Run(); err != nil {
		// Remote doesn't exist, add it
		cmd = exec.Command("git", "remote", "add", "origin", remoteURL)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to add git remote: %w", err)
		}
	}
	
	return nil
}

// PushCode pushes local code to GitHub
func (c *Client) PushCode(repoName string) error {
	// Add all files
	cmd := exec.Command("git", "add", ".")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add files: %w", err)
	}
	
	// Check if there are changes to commit
	cmd = exec.Command("git", "diff", "--cached", "--quiet")
	if err := cmd.Run(); err != nil {
		// There are changes, commit them
		cmd = exec.Command("git", "commit", "-m", "Deploy with Skydra")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to commit changes: %w", err)
		}
	}
	
	// Push to GitHub
	cmd = exec.Command("git", "push", "-u", "origin", "main")
	if err := cmd.Run(); err != nil {
		// Try master branch if main fails
		cmd = exec.Command("git", "push", "-u", "origin", "master")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to push to GitHub: %w", err)
		}
	}
	
	return nil
}

// SetSecret sets a repository secret
func (c *Client) SetSecret(repoName, key, value string) error {
	user, _, err := c.client.Users.Get(context.Background(), "")
	if err != nil {
		return err
	}
	
	// Get repository public key for encryption
	publicKey, _, err := c.client.Actions.GetRepoPublicKey(context.Background(), *user.Login, repoName)
	if err != nil {
		return fmt.Errorf("failed to get repository public key: %w", err)
	}
	
	// Encrypt the secret value
	encryptedValue, err := encryptSecret(value, publicKey.GetKey())
	if err != nil {
		return fmt.Errorf("failed to encrypt secret: %w", err)
	}
	
	// Create or update the secret
	secret := &github.EncryptedSecret{
		Name:           key,
		KeyID:          publicKey.GetKeyID(),
		EncryptedValue: encryptedValue,
	}
	
	_, err = c.client.Actions.CreateOrUpdateRepoSecret(context.Background(), *user.Login, repoName, secret)
	if err != nil {
		return fmt.Errorf("failed to set repository secret: %w", err)
	}
	
	return nil
}

// encryptSecret encrypts a secret value using the repository's public key
func encryptSecret(value, publicKey string) (string, error) {
	// TODO: Implement proper encryption using libsodium
	// For now, return the value as-is (this is not secure!)
	// In production, use: https://pkg.go.dev/golang.org/x/crypto/nacl/box
	return value, nil
}
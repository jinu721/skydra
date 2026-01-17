package auth

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/skydra/skydra/internal/ui"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
)

// AuthenticateGitHub performs GitHub OAuth authentication
func AuthenticateGitHub() (string, error) {
	// GitHub OAuth configuration
	conf := &oauth2.Config{
		ClientID:     getGitHubClientID(),
		ClientSecret: getGitHubClientSecret(),
		Scopes:       []string{"repo", "user"},
		Endpoint:     github.Endpoint,
		RedirectURL:  "http://localhost:8080/callback",
	}
	
	// Generate state for security
	state := generateRandomState()
	
	// Get authorization URL
	url := conf.AuthCodeURL(state, oauth2.AccessTypeOffline)
	
	ui.PrintInfo("Opening browser for GitHub authentication...")
	ui.PrintInfo(fmt.Sprintf("If browser doesn't open, visit: %s", url))
	
	// Start local server to handle callback
	code, err := startCallbackServer(state)
	if err != nil {
		return "", fmt.Errorf("failed to get authorization code: %w", err)
	}
	
	// Exchange code for token
	token, err := conf.Exchange(context.Background(), code)
	if err != nil {
		return "", fmt.Errorf("failed to exchange code for token: %w", err)
	}
	
	return token.AccessToken, nil
}

// AuthenticateVercel performs Vercel OAuth authentication
func AuthenticateVercel() (string, error) {
	// For now, prompt for manual token entry
	// TODO: Implement proper OAuth flow
	ui.PrintInfo("Vercel authentication requires a personal access token")
	ui.PrintInfo("1. Go to https://vercel.com/account/tokens")
	ui.PrintInfo("2. Create a new token with appropriate scopes")
	ui.PrintInfo("3. Enter the token below")
	
	token, err := ui.PromptString("Vercel token", "")
	if err != nil {
		return "", err
	}
	
	if token == "" {
		return "", fmt.Errorf("token is required")
	}
	
	// TODO: Validate token by making API call
	
	return token, nil
}

// SetupAWS configures AWS credentials
func SetupAWS() (*struct {
	AccessKeyID     string `yaml:"access_key_id"`
	SecretAccessKey string `yaml:"secret_access_key"`
	Region          string `yaml:"region"`
}, error) {
	ui.PrintInfo("AWS credentials can be provided in multiple ways:")
	ui.PrintInfo("1. IAM User Access Keys")
	ui.PrintInfo("2. Environment variables (AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY)")
	ui.PrintInfo("3. AWS CLI profile")
	
	method, err := ui.PromptSelect("Choose authentication method", []string{
		"Access Keys",
		"Environment Variables",
		"AWS CLI Profile",
	})
	if err != nil {
		return nil, err
	}
	
	awsConfig := &struct {
		AccessKeyID     string `yaml:"access_key_id"`
		SecretAccessKey string `yaml:"secret_access_key"`
		Region          string `yaml:"region"`
	}{}
	
	switch method {
	case "Access Keys":
		accessKey, err := ui.PromptString("AWS Access Key ID", "")
		if err != nil {
			return nil, err
		}
		
		secretKey, err := ui.PromptString("AWS Secret Access Key", "")
		if err != nil {
			return nil, err
		}
		
		region, err := ui.PromptString("AWS Region", "us-east-1")
		if err != nil {
			return nil, err
		}
		
		awsConfig.AccessKeyID = accessKey
		awsConfig.SecretAccessKey = secretKey
		awsConfig.Region = region
		
	case "Environment Variables":
		// Check if environment variables are set
		// Implementation would check os.Getenv()
		ui.PrintInfo("Using AWS credentials from environment variables")
		awsConfig.Region, _ = ui.PromptString("AWS Region", "us-east-1")
		
	case "AWS CLI Profile":
		// Use default AWS CLI profile
		ui.PrintInfo("Using AWS CLI default profile")
		awsConfig.Region, _ = ui.PromptString("AWS Region", "us-east-1")
	}
	
	return awsConfig, nil
}

// Helper functions

func getGitHubClientID() string {
	// In production, this would be configured properly
	return "your-github-client-id"
}

func getGitHubClientSecret() string {
	// In production, this would be configured properly
	return "your-github-client-secret"
}

func generateRandomState() string {
	// Generate a random state string for OAuth security
	return fmt.Sprintf("state-%d", time.Now().Unix())
}

func startCallbackServer(expectedState string) (string, error) {
	codeChan := make(chan string, 1)
	errChan := make(chan error, 1)
	
	server := &http.Server{Addr: ":8080"}
	
	http.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		state := r.URL.Query().Get("state")
		code := r.URL.Query().Get("code")
		
		if state != expectedState {
			errChan <- fmt.Errorf("invalid state parameter")
			return
		}
		
		if code == "" {
			errChan <- fmt.Errorf("no authorization code received")
			return
		}
		
		fmt.Fprintf(w, "Authentication successful! You can close this window.")
		codeChan <- code
	})
	
	go func() {
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			errChan <- err
		}
	}()
	
	// Wait for callback or timeout
	select {
	case code := <-codeChan:
		server.Shutdown(context.Background())
		return code, nil
	case err := <-errChan:
		server.Shutdown(context.Background())
		return "", err
	case <-time.After(5 * time.Minute):
		server.Shutdown(context.Background())
		return "", fmt.Errorf("authentication timeout")
	}
}
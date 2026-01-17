package vercel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/skydra/skydra/internal/config"
)

// Client wraps Vercel API operations
type Client struct {
	token   string
	baseURL string
}

// New creates a new Vercel client
func New(token string) *Client {
	return &Client{
		token:   token,
		baseURL: "https://api.vercel.com",
	}
}

// Project represents a Vercel project
type Project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Link struct {
		Type string `json:"type"`
		Repo string `json:"repo"`
	} `json:"link"`
}

// Deployment represents a Vercel deployment
type Deployment struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

// DeployFrontend deploys frontend to Vercel
func (c *Client) DeployFrontend(projectConfig *config.ProjectConfig, backendURL string) (string, error) {
	// Check if project exists
	project, err := c.getProject(projectConfig.Name)
	if err != nil {
		// Create new project
		project, err = c.createProject(projectConfig)
		if err != nil {
			return "", fmt.Errorf("failed to create Vercel project: %w", err)
		}
	}
	
	// Set environment variables
	if err := c.setEnvironmentVariable(project.ID, "REACT_APP_API_URL", backendURL); err != nil {
		return "", fmt.Errorf("failed to set environment variables: %w", err)
	}
	
	// Trigger deployment
	deployment, err := c.createDeployment(project.ID)
	if err != nil {
		return "", fmt.Errorf("failed to create deployment: %w", err)
	}
	
	return fmt.Sprintf("https://%s", deployment.URL), nil
}

// DestroyFrontend removes Vercel project
func (c *Client) DestroyFrontend(projectConfig *config.ProjectConfig) error {
	project, err := c.getProject(projectConfig.Name)
	if err != nil {
		// Project doesn't exist, nothing to destroy
		return nil
	}
	
	return c.deleteProject(project.ID)
}

// getProject retrieves a project by name
func (c *Client) getProject(name string) (*Project, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/v9/projects/%s", c.baseURL, name), nil)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("project not found")
	}
	
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}
	
	var project Project
	if err := json.NewDecoder(resp.Body).Decode(&project); err != nil {
		return nil, err
	}
	
	return &project, nil
}

// createProject creates a new Vercel project
func (c *Client) createProject(projectConfig *config.ProjectConfig) (*Project, error) {
	payload := map[string]interface{}{
		"name": projectConfig.Name,
		"gitRepository": map[string]string{
			"type": "github",
			"repo": fmt.Sprintf("user/%s", projectConfig.Name), // TODO: Get actual GitHub username
		},
		"buildCommand":    "npm run build",
		"outputDirectory": "build",
		"installCommand":  "npm install",
		"rootDirectory":   projectConfig.Frontend.Path,
	}
	
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/v9/projects", c.baseURL), bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		return nil, fmt.Errorf("failed to create project, status: %d", resp.StatusCode)
	}
	
	var project Project
	if err := json.NewDecoder(resp.Body).Decode(&project); err != nil {
		return nil, err
	}
	
	return &project, nil
}

// setEnvironmentVariable sets an environment variable for the project
func (c *Client) setEnvironmentVariable(projectID, key, value string) error {
	payload := map[string]interface{}{
		"key":    key,
		"value":  value,
		"target": []string{"production", "preview", "development"},
	}
	
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/v9/projects/%s/env", c.baseURL, projectID), bytes.NewBuffer(jsonPayload))
	if err != nil {
		return err
	}
	
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		return fmt.Errorf("failed to set environment variable, status: %d", resp.StatusCode)
	}
	
	return nil
}

// createDeployment triggers a new deployment
func (c *Client) createDeployment(projectID string) (*Deployment, error) {
	payload := map[string]interface{}{
		"name":   projectID,
		"target": "production",
	}
	
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/v13/deployments", c.baseURL), bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		return nil, fmt.Errorf("failed to create deployment, status: %d", resp.StatusCode)
	}
	
	var deployment Deployment
	if err := json.NewDecoder(resp.Body).Decode(&deployment); err != nil {
		return nil, err
	}
	
	return &deployment, nil
}

// deleteProject deletes a Vercel project
func (c *Client) deleteProject(projectID string) error {
	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/v9/projects/%s", c.baseURL, projectID), nil)
	if err != nil {
		return err
	}
	
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != 200 && resp.StatusCode != 204 {
		return fmt.Errorf("failed to delete project, status: %d", resp.StatusCode)
	}
	
	return nil
}
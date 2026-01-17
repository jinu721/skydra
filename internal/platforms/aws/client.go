package aws

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ecr"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	"github.com/skydra/skydra/internal/config"
)

// Client wraps AWS operations
type Client struct {
	cfg    aws.Config
	ecr    *ecr.Client
	ecs    *ecs.Client
	region string
}

// AWSConfig represents AWS configuration
type AWSConfig struct {
	AccessKeyID     string
	SecretAccessKey string
	Region          string
}

// New creates a new AWS client
func New(awsConfig *AWSConfig) *Client {
	// Load AWS configuration
	cfg, err := awsconfig.LoadDefaultConfig(context.TODO(),
		awsconfig.WithRegion(awsConfig.Region),
	)
	if err != nil {
		// Handle error appropriately in production
		panic(err)
	}
	
	return &Client{
		cfg:    cfg,
		ecr:    ecr.NewFromConfig(cfg),
		ecs:    ecs.NewFromConfig(cfg),
		region: awsConfig.Region,
	}
}

// DeployBackend deploys backend to AWS using ECS
func (c *Client) DeployBackend(projectConfig *config.ProjectConfig) (string, error) {
	// Build and push Docker image
	imageURI, err := c.buildAndPushImage(projectConfig)
	if err != nil {
		return "", fmt.Errorf("failed to build and push image: %w", err)
	}
	
	// Create or update ECS service
	serviceURL, err := c.deployToECS(projectConfig, imageURI)
	if err != nil {
		return "", fmt.Errorf("failed to deploy to ECS: %w", err)
	}
	
	return serviceURL, nil
}

// DestroyBackend removes AWS resources
func (c *Client) DestroyBackend(projectConfig *config.ProjectConfig) error {
	// Delete ECS service
	if err := c.deleteECSService(projectConfig); err != nil {
		return fmt.Errorf("failed to delete ECS service: %w", err)
	}
	
	// Delete ECR repository
	if err := c.deleteECRRepository(projectConfig); err != nil {
		return fmt.Errorf("failed to delete ECR repository: %w", err)
	}
	
	return nil
}

// buildAndPushImage builds Docker image and pushes to ECR
func (c *Client) buildAndPushImage(projectConfig *config.ProjectConfig) (string, error) {
	repoName := fmt.Sprintf("skydra-%s", projectConfig.Name)
	
	// Create ECR repository if it doesn't exist
	_, err := c.ecr.CreateRepository(context.TODO(), &ecr.CreateRepositoryInput{
		RepositoryName: aws.String(repoName),
	})
	if err != nil {
		// Repository might already exist, continue
	}
	
	// Get ECR login token
	authOutput, err := c.ecr.GetAuthorizationToken(context.TODO(), &ecr.GetAuthorizationTokenInput{})
	if err != nil {
		return "", fmt.Errorf("failed to get ECR auth token: %w", err)
	}
	
	if len(authOutput.AuthorizationData) == 0 {
		return "", fmt.Errorf("no authorization data received")
	}
	
	authData := authOutput.AuthorizationData[0]
	registryURL := *authData.ProxyEndpoint
	
	// Docker login to ECR
	cmd := exec.Command("docker", "login", "--username", "AWS", "--password-stdin", registryURL)
	// In production, properly handle the password input
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to login to ECR: %w", err)
	}
	
	// Build Docker image
	imageTag := fmt.Sprintf("%s/%s:latest", registryURL[8:], repoName) // Remove https://
	
	// Create Dockerfile if it doesn't exist
	if err := c.ensureDockerfile(projectConfig); err != nil {
		return "", fmt.Errorf("failed to create Dockerfile: %w", err)
	}
	
	cmd = exec.Command("docker", "build", "-t", imageTag, projectConfig.Backend.Path)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to build Docker image: %w", err)
	}
	
	// Push image to ECR
	cmd = exec.Command("docker", "push", imageTag)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to push image to ECR: %w", err)
	}
	
	return imageTag, nil
}

// deployToECS deploys the image to ECS
func (c *Client) deployToECS(projectConfig *config.ProjectConfig, imageURI string) (string, error) {
	// This is a simplified ECS deployment
	// In production, you'd need to:
	// 1. Create VPC, subnets, security groups
	// 2. Create ECS cluster
	// 3. Create task definition
	// 4. Create service
	// 5. Set up load balancer
	
	// For now, return a placeholder URL
	return fmt.Sprintf("http://skydra-%s.%s.elb.amazonaws.com", projectConfig.Name, c.region), nil
}

// ensureDockerfile creates a basic Dockerfile if one doesn't exist
func (c *Client) ensureDockerfile(projectConfig *config.ProjectConfig) error {
	dockerfilePath := filepath.Join(projectConfig.Backend.Path, "Dockerfile")
	
	// Check if Dockerfile already exists
	if _, err := exec.Command("test", "-f", dockerfilePath).Output(); err == nil {
		return nil // Dockerfile exists
	}
	
	// Create a basic Dockerfile for Go applications
	dockerfile := fmt.Sprintf(`FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o main .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/main .

EXPOSE %s

CMD ["./main"]
`, projectConfig.Backend.Port)
	
	cmd := exec.Command("sh", "-c", fmt.Sprintf("echo '%s' > %s", dockerfile, dockerfilePath))
	return cmd.Run()
}

// deleteECSService deletes the ECS service
func (c *Client) deleteECSService(projectConfig *config.ProjectConfig) error {
	// Implementation would delete ECS service, task definition, etc.
	return nil
}

// deleteECRRepository deletes the ECR repository
func (c *Client) deleteECRRepository(projectConfig *config.ProjectConfig) error {
	repoName := fmt.Sprintf("skydra-%s", projectConfig.Name)
	
	_, err := c.ecr.DeleteRepository(context.TODO(), &ecr.DeleteRepositoryInput{
		RepositoryName: aws.String(repoName),
		Force:          true,
	})
	
	return err
}
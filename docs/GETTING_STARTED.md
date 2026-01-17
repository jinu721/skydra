# Getting Started with Skydra

This guide will walk you through deploying your first full-stack application with Skydra.

## Prerequisites

- Go 1.21 or later
- Git
- Docker (for backend deployment)
- A GitHub account
- A Vercel account
- An AWS account

## Installation

Install Skydra globally:

```bash
go install github.com/skydra/skydra/cmd/skydra@latest
```

Verify installation:

```bash
skydra --help
```

## Project Setup

### 1. Prepare Your Project

Ensure your project has the following structure:

```
my-project/
├── frontend/          # Your React/Vue/Angular app
│   ├── package.json
│   ├── src/
│   └── public/
├── backend/           # Your API server
│   ├── main.go        # Or main.py, server.js, etc.
│   └── go.mod
└── README.md
```

### 2. Initialize Skydra

Navigate to your project root and run:

```bash
skydra init
```

You'll be prompted for:
- **Project name**: A unique identifier for your project
- **Frontend path**: Relative path to your frontend code (default: `./frontend`)
- **Backend path**: Relative path to your backend code (default: `./backend`)
- **Backend port**: Port your backend server runs on (default: `8080`)

This creates a `.skydra/config.yaml` file with your project configuration.

### 3. Authenticate with Services

Run the authentication command:

```bash
skydra login
```

This will guide you through authenticating with:

#### GitHub
- Opens browser for OAuth authentication
- Requires permissions for repositories and secrets

#### Vercel
- Prompts for personal access token
- Get token from: https://vercel.com/account/tokens

#### AWS
- Choose from multiple authentication methods:
  - IAM User Access Keys
  - Environment variables
  - AWS CLI profile

## First Deployment

### 1. Deploy Your Application

Run the deployment command:

```bash
skydra deploy
```

Skydra will:
1. Ensure your code is in a Git repository
2. Create/update GitHub repository
3. Build and deploy backend to AWS ECS
4. Deploy frontend to Vercel
5. Wire frontend and backend together

### 2. Check Deployment Status

View your deployment:

```bash
skydra status
```

This shows:
- Project configuration
- Frontend and backend URLs
- Deployment status

## Environment Variables

### Setting Variables

Add environment variables for your application:

```bash
skydra env set DATABASE_URL=postgres://user:pass@host:5432/db
skydra env set API_KEY=your-secret-key
skydra env set NODE_ENV=production
```

### Syncing to Platforms

Sync variables to all platforms:

```bash
skydra env sync
```

This updates:
- GitHub repository secrets
- Vercel environment variables
- AWS container environment

### Viewing Variables

List current variables (values are masked for security):

```bash
skydra env list
```

## Viewing Logs

Stream logs from your deployments:

```bash
# View all logs
skydra logs

# View only backend logs
skydra logs --service backend

# Follow logs in real-time
skydra logs --follow

# Limit number of lines
skydra logs --lines 50
```

## Making Changes

### Code Updates

After making code changes:

1. Commit your changes to Git
2. Run `skydra deploy` again
3. Skydra will detect changes and redeploy

### Configuration Updates

To change project configuration:

1. Edit `.skydra/config.yaml`
2. Run `skydra deploy` to apply changes

## Cleanup

To remove all deployed resources:

```bash
skydra destroy
```

This will:
- Delete Vercel project
- Remove AWS ECS service and ECR repository
- Clean up local deployment info

**Warning**: This action is irreversible. Use `--force` to skip confirmation.

## Troubleshooting

### Common Issues

1. **Authentication Errors**
   - Re-run `skydra login`
   - Check token permissions

2. **Build Failures**
   - Ensure your frontend has `package.json` with build script
   - Ensure your backend has proper Dockerfile or can be containerized

3. **Deployment Timeouts**
   - Check AWS service limits
   - Verify Vercel project settings

### Getting Help

- Check logs: `skydra logs`
- View status: `skydra status`
- GitHub Issues: https://github.com/skydra/skydra/issues

## Next Steps

- Set up custom domains
- Configure CI/CD with GitHub Actions
- Add monitoring and alerts
- Scale your infrastructure

For advanced configuration, see the [Configuration Guide](CONFIGURATION.md).
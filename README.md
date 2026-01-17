# Skydra

CLI-first deployment orchestration tool for full-stack applications.

## Overview

Skydra automates production deployment for full-stack projects by running on top of GitHub, Vercel, and AWS. Deploy with one command, no cloud dashboards required.

## Features

- **One-command deployment**: `skydra deploy`
- **No cloud UI usage**: Everything through CLI
- **No manual infrastructure setup**: Automated nginx, load balancers, etc.
- **User owns all infrastructure**: No vendor lock-in
- **Pure CLI experience**: Professional deployment tool

## Supported Platforms

- **GitHub**: Source control and secrets management
- **Vercel**: Frontend hosting (React, Vue, etc.)
- **AWS**: Backend hosting (Docker containers on ECS)

## Installation

```bash
go install github.com/skydra/skydra/cmd/skydra@latest
```

## Quick Start

1. **Initialize project**:
   ```bash
   skydra init
   ```

2. **Authenticate with services**:
   ```bash
   skydra login
   ```

3. **Deploy to production**:
   ```bash
   skydra deploy
   ```

## Commands

- `skydra init` - Initialize project configuration
- `skydra login` - Authenticate with GitHub, Vercel, and AWS
- `skydra deploy` - Deploy frontend and backend
- `skydra status` - Show deployment status
- `skydra logs` - View deployment logs
- `skydra env set KEY=VALUE` - Set environment variable
- `skydra env sync` - Sync environment variables to all platforms
- `skydra destroy` - Remove all deployed resources

## Project Structure

Skydra expects your project to have separate frontend and backend directories:

```
my-project/
├── frontend/          # React, Vue, etc.
│   ├── package.json
│   └── src/
├── backend/           # Go, Node.js, Python, etc.
│   ├── main.go
│   └── Dockerfile     # Optional, will be generated
└── .skydra/          # Configuration (created by init)
    └── config.yaml
```

## Configuration

Project configuration is stored in `.skydra/config.yaml`:

```yaml
name: my-project
frontend:
  path: ./frontend
  platform: vercel
backend:
  path: ./backend
  platform: aws
  port: "8080"
```

## Authentication

Authentication tokens are stored securely in `~/.skydra/auth.yaml`:

- **GitHub**: OAuth token with repo and secrets permissions
- **Vercel**: Personal access token
- **AWS**: Access keys or IAM role

## Environment Variables

Manage environment variables across all platforms:

```bash
# Set variables
skydra env set DATABASE_URL=postgres://...
skydra env set API_KEY=secret123

# List variables (values are masked)
skydra env list

# Sync to all platforms
skydra env sync

# Remove variable
skydra env remove API_KEY
```

## Security

- Minimal required permissions for each service
- Tokens stored locally with restricted file permissions
- No hardcoded secrets in code
- User can revoke access anytime

## Development

```bash
# Clone repository
git clone https://github.com/jinu21/skydra.git
cd skydra

# Install dependencies
go mod tidy

# Build
go build -o skydra cmd/skydra/main.go

# Run
./skydra --help
```

## License

MIT License - see [LICENSE](LICENSE) file for details.
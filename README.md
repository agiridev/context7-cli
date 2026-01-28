# Context7 CLI

A command-line interface for the Context7 API that enables searching for libraries and retrieving documentation context for enhanced development workflows.

## Features

- **Library Search**: Find libraries and their available versions
- **Documentation Context**: Retrieve relevant documentation snippets for your queries
- **Multiple Output Formats**: JSON, Markdown, and Toon (ASCII art) formatting
- **Secure Authentication**: API key stored locally with restricted permissions
- **Version Pinning**: Get version-specific documentation for accuracy

## Installation

### Prerequisites

- Go 1.25.1 or later

### Build from Source

```bash
# Clone the repository
git clone https://github.com/user/context7.git
cd context7

# Build the binary
go build -o context7 .

# Optional: Install globally
go install
```

### Verify Installation

```bash
./context7 --version
```

## Quick Start

### 1. Get Your API Key

Get your API key from the [Context7 Dashboard](https://context7.com/dashboard).

### 2. Set Up Authentication

```bash
context7 auth set ctx7sk_your_api_key_here
```

### 3. Search for a Library

```bash
context7 library -n "react" -q "state management"
```

### 4. Get Documentation Context

```bash
# Basic usage
context7 context -l "/facebook/react" -q "useEffect"

# With version pinning (recommended)
context7 context -l "/facebook/react/v18.2.0" -q "useEffect"
```

## Version Pinning (Best Practice)

For consistent and accurate documentation, always use versioned library IDs:

### Why Version Pinning Matters

- Documentation varies between library versions
- Ensures you get docs matching your project's dependencies
- Prevents confusion from version-specific API changes

### How to Use Version Pinning

1. **Find Available Versions**
   ```bash
   context7 library -n "nextjs" -q "server components"
   # Output includes: Versions: v15.1.8, v14.2.0, v13.5.0
   ```

2. **Use Versioned Library ID**
   ```bash
   # Append version to library ID
   context7 context -l "/vercel/next.js/v15.1.8" -q "how to create server components"
   ```

### Example Workflow

```bash
# Step 1: Search for library and note versions
context7 library -n "react" -q "hooks"
# Output shows: /facebook/react with versions v18.2.0, v17.0.2

# Step 2: Use specific version for your project
context7 context -l "/facebook/react/v18.2.0" -q "useState hook examples"
```

## Command Reference

| Command | Description |
|---------|-------------|
| `context7 auth set <key>` | Save API key for authentication |
| `context7 auth status` | Check current authentication status |
| `context7 auth unset` | Remove stored API key |
| `context7 library -n <name> -q <query>` | Search for libraries |
| `context7 context -l <libraryId> -q <query>` | Get documentation context |
| `context7 completion <shell>` | Generate shell completion script |

### Global Flags

| Flag | Description |
|------|-------------|
| `-h, --help` | Display help information |
| `-v, --version` | Display version information |

### Library Command Flags

| Flag | Short | Required | Default | Description |
|------|-------|----------|---------|-------------|
| `--name` | `-n` | Yes | - | Library name to search |
| `--query` | `-q` | Yes | - | Query for relevance ranking |
| `--format` | `-f` | No | `markdown` | Output format |

### Context Command Flags

| Flag | Short | Required | Default | Description |
|------|-------|----------|---------|-------------|
| `--libraryId` | `-l` | Yes | - | Library ID (with optional version) |
| `--query` | `-q` | Yes | - | Question or task |
| `--format` | `-f` | No | `markdown` | Output format |

## Output Formats

### JSON (`-f json`)

Raw JSON output, useful for scripting and programmatic access:

```bash
context7 library -n "react" -q "hooks" -f json
```

### Markdown (`-f markdown`)

Human-readable formatted output (default):

```bash
context7 context -l "/facebook/react" -q "useEffect" -f markdown
```

### Toon (`-f toon`)

ASCII art styled output with decorative boxes:

```bash
context7 context -l "/facebook/react" -q "useEffect" -f toon
```

## Shell Completion

The `completion` command prints a shell completion script to stdout. It does not modify your shell automatically, so you need to source it or add it to your shell profile.

### Temporary (current shell)

```bash
# Bash
source <(context7 completion bash)

# Zsh
source <(context7 completion zsh)
```

### Persistent (recommended)

```bash
# Bash
context7 completion bash > ~/.bash_completion.d/context7
echo "source ~/.bash_completion.d/context7" >> ~/.bashrc

# Zsh
context7 completion zsh > ~/.zsh/completions/_context7
echo "fpath=(~/.zsh/completions $fpath)" >> ~/.zshrc
```

## Error Handling

### Common Errors and Solutions

| Error | Cause | Solution |
|-------|-------|----------|
| `Not authenticated` | No API key configured | Run `context7 auth set <key>` |
| `Invalid API key` | API key is incorrect | Verify key at dashboard, re-run `auth set` |
| `Rate limit exceeded` | Too many requests | Wait and retry later |
| `Library not found` | Invalid library ID | Use `context7 library` to find correct ID |
| `Library is being processed` | New library indexing | Wait a few minutes and retry |
| `Library cannot be processed` | Library too large/no code | Try a different library |

### Authentication Issues

```bash
# Check current status
context7 auth status

# Re-authenticate if needed
context7 auth unset
context7 auth set ctx7sk_your_new_key
```

## Configuration

### API Key Storage

Your API key is stored securely in a platform-specific location:

| Platform | Location |
|----------|----------|
| **Linux** | `~/.local/share/context7/auth.json` |
| **macOS** | `~/Library/Application Support/context7/auth.json` |
| **Windows** | `%APPDATA%\context7\auth.json` |

**Permissions (Linux/macOS):**
- Directory: `0700` (owner only)
- File: `0600` (owner read/write only)

**Windows:** Uses default ACLs; APPDATA is user-specific by default.

### Environment

| Property | Value |
|----------|-------|
| API Base URL | `https://context7.com` |
| HTTP Timeout | 30 seconds |

## Examples

### Complete Workflow

```bash
# 1. Set up authentication
context7 auth set ctx7sk_abc123xyz

# 2. Verify authentication
context7 auth status
# Output: Authenticated. API key: ****xyz

# 3. Search for libraries
context7 library -n "react" -q "state management"

# 4. Get context with version pinning
context7 context -l "/facebook/react/v18.2.0" -q "useState hook examples"

# 5. Get JSON output for scripting
context7 context -l "/facebook/react/v18.2.0" -q "useState" -f json | jq '.[]'
```

### Scripting Example

```bash
#!/bin/bash
# Get React documentation and save to file
context7 context -l "/facebook/react/v18.2.0" -q "hooks overview" -f markdown > react-hooks.md
```

### Integration with AI Tools

This repo includes an Anthropic Skills pattern skill you can add to common coding agents:

- Skill location: `skills/context7-cli/skill.md`
- What it does: enables agents to call the Context7 CLI for library search and documentation context

To use it, copy or symlink the `skills/context7-cli` folder into your agent's skills directory (or add it to your agent's skill config), then enable the `context7-cli` skill in that agent.

## Development

### Building

```bash
go build -o context7 .
```

### Building with Version

```bash
go build -ldflags "-X github.com/user/context7/cmd.Version=1.0.0" -o context7 .
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/auth/
go test ./internal/api/
go test ./internal/output/
go test ./cmd/
```

## License

[Add your license here]

## Support

- Report issues: [GitHub Issues](https://github.com/user/context7/issues)
- API Documentation: [Context7 Docs](https://context7.com/docs)
- Get API Key: [Context7 Dashboard](https://context7.com/dashboard)

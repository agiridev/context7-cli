# Context7 CLI - Tech Stack

## Overview

Context7 CLI is a command-line tool for interacting with the Context7 API to search libraries and retrieve documentation context.

## Tech Stack

| Component | Technology | Version |
|-----------|-----------|---------|
| Language | Go | 1.25.1 |
| CLI Framework | Cobra | 1.10.2 |
| HTTP Client | net/http | Standard Library |
| JSON Encoding | encoding/json | Standard Library |
| File I/O | os, io/ioutil | Standard Library |

## External API

- **Context7 API**: `https://context7.com`
- Endpoints:
  - `GET /api/v2/libs/search` - Library search
  - `GET /api/v2/context` - Documentation context retrieval

## Project Structure

```
context7/
├── cmd/              # CLI commands (root, auth, library, context)
├── internal/
│   ├── api/         # HTTP client and API wrappers
│   ├── auth/        # API key storage management
│   └── output/     # Output formatters (json, markdown, toon)
├── main.go         # Application entry point
├── go.mod          # Go module definition
└── go.sum          # Dependency checksums
```

## Key Design Decisions

- **Cobra v1.10.2**: Modern, well-maintained CLI framework with built-in help generation
- **No external HTTP library**: Using standard library's `net/http` for simplicity and security
- **Local formatting**: Always request JSON from API, handle output formatting locally for consistency
- **Version pinning**: Recommended workflow using library IDs with version suffixes

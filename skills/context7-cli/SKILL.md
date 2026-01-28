---
name: context7-cli
description: Use when interacting with the Context7 CLI to authenticate, search for library IDs, or retrieve up-to-date documentation context (for example, finding a versioned library ID and querying for API usage details). Also use for generating shell completion scripts or checking CLI usage details.
---

# Context7 CLI

## Overview
Use the Context7 CLI to fetch current documentation context for libraries. Authentication is typically already done; treat the auth commands as reference, and proceed with library search and context retrieval if a key is already set. Prefer versioned library IDs to align results with project dependencies.

## Quick Start
1. Set API key: `context7 auth set <api-key>`
2. Find library ID: `context7 library -n "<name>" -q "<task>"`
3. Get context: `context7 context -l "<library-id>" -q "<question>"`

## Workflow

### 1. Authenticate (reference)
- Assume authentication is already configured unless the user says otherwise.
- If no key is set, proceed by requesting the user to run `context7 auth set <api-key>`.
- Check status: `context7 auth status`
- Set key: `context7 auth set <api-key>`
- Remove key: `context7 auth unset`
- API key storage: `~/.local/share/context7/auth.json`

### 2. Search for a library ID
- Command: `context7 library -n "<name>" -q "<task>"`
- Output format: `-f json|markdown|toon` (default: markdown)
- Capture the library ID from results and prefer a versioned ID such as `/facebook/react/v18.2.0`.

### 3. Fetch documentation context
- Command: `context7 context -l "<library-id>" -q "<question>"`
- Output format: `-f json|markdown|toon` (default: markdown)
- Use a versioned library ID whenever possible.

## Tips
- For scripting or piping, prefer JSON output with `-f json`.
- If you need details for a command, run `context7 <command> --help`.
- Generate shell completion scripts with `context7 completion --help`.

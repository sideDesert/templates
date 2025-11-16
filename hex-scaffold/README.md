# Hex-Scaffold

A charming CLI tool for scaffolding Go projects using the hexagonal architecture pattern.

## Features

- 🎯 **Interactive Mode**: Beautiful TUI built with Charm SDK
- 📁 **Project Creation**: Create new projects from the go-hex template
- 🏗️ **Feature Scaffolding**: Generate features with core domain, HTTP adapters, and FX modules
- ⬡ **Hexagonal Architecture**: Follows clean architecture patterns
- 🎨 **Beautiful UI**: ASCII art and styled terminal interface

## Usage

### Interactive Mode (Default)

```bash
./hex-scaffold
```

Launches the interactive TUI where you can choose between:
- Creating a new project from template
- Adding a new feature to existing project
- Exit

### Quick Commands

```bash
# Quick project creation
./hex-scaffold project

# Quick feature addition
./hex-scaffold feature
```

## Installation

1. Clone the repository
2. Build the executable:

```bash
go build .
```

## Configuration

The CLI uses the `GO_PROJECT_TEMPLATES` environment variable to locate templates. If not set, it defaults to looking for templates in:
- Current directory (for `go-hex` template)
- Parent directory (`../go-hex`)
- Environment-specified location

## Feature Generation

When creating a feature, the CLI generates:

### Core Domain
- **Entity**: Domain model struct
- **Port**: Repository interface definition
- **Service**: Business logic implementation

### HTTP Adapter
- **Handler**: HTTP request/response handlers
- **Routes**: RESTful endpoint definitions

### Module Registration
- **FX Module**: Dependency injection setup using Uber FX

## Architecture

The generated code follows hexagonal architecture principles:

```
internal/features/{feature}/
├── core/
│   ├── entity.go       # Domain model
│   ├── port.go         # Repository interface
│   └── service.go      # Business logic
├── adapters/
│   └── http/
│       └── handler.go  # HTTP handlers
└── module.go           # FX module registration
```

## Example

```bash
$ ./hex-scaffold

    ___   __  __ _       _     _
   / __| /  \/  | |     | |   (_)
  | (___ | .  . | | __ _| |__  _  ___  ___
   \___ \| |\/| | |/ _` | '_ \| |/ _ \/ __|
   ____) | |  | | | (_| | | | | |  __/\__ \
  |_____/|_|  |_|_|\__,_|_| |_|_|\___||___/

        ⬡ HEXAGONAL PROJECT SCAFFOLDER ⬡

What would you like to create?

❯ New Project from Template
  New Feature in Existing Project
  Exit
```

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Styling
- [Bubbles](https://github.com/charmbracelet/bubbles) - UI components

## License

MIT License
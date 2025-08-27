# ContextGen

A simple, fast, and configurable command-line tool to generate a comprehensive, LLM-friendly context from a project directory.

It creates a single text output that includes a filtered directory tree structure followed by the contents of all relevant source code files, making it easy to copy-paste the entire project context into a large language model prompt.

## Overview

When working with LLMs like GPT-4 or Claude, providing the full context of a codebase is crucial for getting accurate and relevant responses. However, manually copying and pasting files is tedious and error-prone. It's also important to exclude irrelevant files and directories like `node_modules`, `.git`, build artifacts, and environment variables.

`ContextGen` automates this process by:
1.  **Generating a directory tree**, ignoring irrelevant folders and files.
2.  **Concatenating the contents** of all non-ignored files, each prepended with its file path.
3.  **Printing everything** to standard output, ready to be piped to a file or your clipboard.

## Features

-   **Single Binary:** A self-contained executable with no runtime dependencies (besides the `tree` command).
-   **Blazing Fast:** Written in Go for high performance, especially on large projects.
-   **Highly Configurable:** Easily extend the built-in ignore list in `main.go` to suit any project's needs.
-   **Smart Filtering:** Automatically excludes dozens of common temporary, build, and dependency folders/files by default.
-   **Clear Output:** Formats the output with clear headers for file paths, making it highly readable for both humans and LLMs.

## Prerequisites

Before you can build and install the tool, you need two things on your system:

1.  **Go Programming Language:** Required to compile the source code. [Installation Guide](https://go.dev/doc/install).
2.  **`tree` command:** Used to generate the directory structure.
    -   On macOS (via Homebrew):
        ```sh
        brew install tree
        ```

## Installation

The recommended way to install `contextgen` is using the standard Go toolchain. This method compiles the source and places the binary in a directory that is part of your system's `PATH`.

#### Step 1: One-Time PATH Setup

You only need to do this once. Add the Go bin directory to your shell's configuration file.

1.  Open your shell configuration file (e.g., `~/.zshrc` for Zsh or `~/.bash_profile` for Bash).
    ```sh
    open ~/.zshrc
    ```
2.  Add the following line to the end of the file:
    ```sh
    export PATH=$PATH:$(go env GOPATH)/bin
    ```
3.  Apply the changes by restarting your terminal or running `source ~/.zshrc`.

#### Step 2: Install the Command

Navigate to the project directory (where `main.go` is located) and run:
```sh
go install
```
This command compiles the code and moves the `contextgen` binary to `~/go/bin/`. The command will now be available globally in your terminal.

## Usage

You can run `contextgen` from any directory.

#### Basic Commands

-   **Analyze the current directory:**
    ```sh
    contextgen
    ```

-   **Analyze a specific directory:**
    ```sh
    contextgen /path/to/your/project
    ```

#### Saving or Copying the Output

-   **Save the context to a file:**
    ```sh
    contextgen /path/to/your/project > project_context.txt
    ```

-   **Copy the context directly to your clipboard (macOS):**
    ```sh
    contextgen | pbcopy
    ```

## Customization

You can customize the list of ignored files and directories by editing the `ignoreList` slice at the top of the `main.go` file.

```go
// main.go

// --- Configuration ---
// A comprehensive list of directories, files, and patterns to ignore.
var ignoreList = []string{
    // Version Control
    ".git",
    ".svn",

    // Dependency & Package Manager Directories
    "node_modules",
    "vendor",
    "venv",
    // ... add your custom patterns here ...
    "my_secret_folder",
    "*.log",
}
```

## Development and Recompiling

If you customize the `ignoreList` or make other changes to `main.go`, you need to recompile and reinstall the tool. Thanks to the `go install` command, this is incredibly simple.

Just navigate to the project directory and run:
```sh
go install
```
Your `contextgen` command will be instantly updated with your changes.

---
### Example Output

Running `contextgen` on a small project might produce output like this:
```
<command: tree -I ".git|node_modules|..." .>

.
├── index.html
└── src
    └── style.css

1 directory, 2 files

<./index.html>

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>My App</title>
    <link rel="stylesheet" href="src/style.css">
</head>
<body>
    <h1>Hello, World!</h1>
</body>
</html>


<./src/style.css>

body {
    font-family: sans-serif;
    background-color: #f0f0f0;
}
```
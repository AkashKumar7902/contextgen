// main.go
package main

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// --- Configuration ---
// A comprehensive list of directories, files, and patterns to ignore.
var ignoreList = []string{
	// Version Control
	".git",
	".svn",
	".hg",

	// Dependency & Package Manager Directories
	"node_modules",
	"vendor",
	"venv",
	".venv",
	"env",
	".env",
	"bower_components",
	".bundle",

	// Build & Output Directories
	"build",
	"dist",
	"target",
	"out",
	"bin",
	"obj",
	".next",
	".nuxt",
	"public", // Common for compiled web assets

	// IDE & Editor Directories
	".vscode",
	".idea",
	".project",
	".classpath",
	".settings",

	// OS-specific
	".DS_Store",
	"Thumbs.db",

	// Language & Framework Specific Caches/Artifacts
	"__pycache__",
	".pytest_cache",
	"htmlcov",
	"*.pyc",
	"*.pyo",
	"*.class",
	"*.jar",
	"*.war",
	"*.ear",
	"*.o",
	"*.a",
	"*.so",
	"*.dll",
	"*.exe",
	"*.gem",

	// Lock Files (often too verbose and not primary source code)
	"package-lock.json",
	"yarn.lock",
	"Gemfile.lock",
	"poetry.lock",
	"Pipfile.lock",
	"go.sum",
	"go.mod", // Can be useful, but often noisy. Add back if needed.

	// Logs & Temporary Files
	"logs",
	"log",
	"tmp",
	"temp",
	"*.log",
	"*.tmp",
	"*.temp",
	"*.swp",
	"*.swo",

	// Environment Files
	"*.env",
	".env.*",
}

// isIgnored checks if a given path should be ignored based on the ignoreList.
func isIgnored(path string) bool {
	base := filepath.Base(path)
	for _, pattern := range ignoreList {
		if matched, _ := filepath.Match(pattern, base); matched {
			return true
		}
	}
	return false
}

func printUsage() {
	fmt.Println("Usage: contextgen [directory]")
	fmt.Println("\nGenerates a context file for LLMs by printing a directory tree")
	fmt.Println("and the content of all non-ignored files.")
	fmt.Println("\nArguments:")
	fmt.Println("  directory    The target directory to process (default: current directory).")
}

func main() {
	// --- Argument Handling ---
	targetDir := "."
	if len(os.Args) > 1 {
		arg := os.Args[1]
		if arg == "-h" || arg == "--help" {
			printUsage()
			os.Exit(0)
		}
		targetDir = arg
	}

	// Verify the target directory exists
	if _, err := os.Stat(targetDir); os.IsNotExist(err) {
		log.Fatalf("Error: Directory '%s' not found.", targetDir)
	}

	// --- Part 1: Print the Directory Tree ---
	if _, err := exec.LookPath("tree"); err != nil {
		log.Fatalln("Error: 'tree' command not found.")
		log.Fatalln("Please install it to continue. On macOS, use: brew install tree")
	}

	treeIgnorePattern := strings.Join(ignoreList, "|")
	
	// Create a string representation of the command for printing
	commandString := fmt.Sprintf("tree -I \"%s\" %s", treeIgnorePattern, targetDir)
	
	// Print the command that will be run
	fmt.Printf("%s>\n\n", commandString)

	// Prepare and run the actual command
	cmd := exec.Command("tree", "-I", treeIgnorePattern, targetDir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("Error running 'tree' command: %v", err)
	}
	fmt.Println()

	// --- Part 2: Print File Paths and Contents ---
	err := filepath.WalkDir(targetDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if isIgnored(path) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		
		if !d.IsDir() {
			fmt.Printf("%s\n\n", path)

			content, err := os.ReadFile(path)
			if err != nil {
				log.Printf("Warning: Could not read file %s: %v", path, err)
				return nil
			}

			fmt.Println(string(content))
			fmt.Println()
		}

		return nil
	})

	if err != nil {
		log.Fatalf("Error walking directory: %v", err)
	}
}

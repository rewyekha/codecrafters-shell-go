package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var _ = fmt.Print

// parseCommand parses a command line with support for single and double quotes and backslash escaping
// Single quotes preserve all characters literally, including spaces
// Double quotes also preserve spaces and special characters (variable expansion comes later)
// Backslash outside quotes escapes the next character and is removed
// Adjacent quoted strings are concatenated into a single argument
func parseCommand(command string) []string {
	var parts []string
	var currentPart strings.Builder
	inSingleQuote := false
	inDoubleQuote := false
	
	for i := 0; i < len(command); i++ {
		ch := command[i]
		
		if ch == '\\' && !inSingleQuote {
			if inDoubleQuote {
				// Backslash in double quotes only escapes certain characters: ", \, $, `, and newline
				if i+1 < len(command) {
					nextChar := command[i+1]
					// Check if the next character is escapable
					if nextChar == '"' || nextChar == '\\' || nextChar == '$' || nextChar == '`' || nextChar == '\n' {
						i++ // Move to next character
						currentPart.WriteByte(nextChar) // Add the escaped character literally
					} else {
						// Backslash is literal if it doesn't escape a special character
						currentPart.WriteByte(ch)
					}
				} else {
					// Backslash at end of string is literal
					currentPart.WriteByte(ch)
				}
			} else {
				// Backslash escapes the next character (only outside quotes)
				if i+1 < len(command) {
					i++ // Move to next character
					currentPart.WriteByte(command[i]) // Add the escaped character literally
				}
			}
		} else if ch == '\'' && !inDoubleQuote {
			// Toggle single quote state (but not if we're in double quotes)
			inSingleQuote = !inSingleQuote
		} else if ch == '"' && !inSingleQuote {
			// Toggle double quote state (but not if we're in single quotes)
			inDoubleQuote = !inDoubleQuote
		} else if ch == ' ' && !inSingleQuote && !inDoubleQuote {
			// Space outside quotes is a delimiter
			if currentPart.Len() > 0 {
				parts = append(parts, currentPart.String())
				currentPart.Reset()
			}
		} else {
			// Regular character or space inside quotes
			currentPart.WriteByte(ch)
		}
	}
	
	// Add the last part if any
	if currentPart.Len() > 0 {
		parts = append(parts, currentPart.String())
	}
	
	return parts
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	
	// Define builtins - strings that the shell recognizes - hehehehehe i did this with a map for O(1) lookups
	builtins := map[string]bool{
		"echo": true,
		"exit": true,
		"type": true,
		"pwd":  true,
		"cd":   true,
	}
	
	// TASK: Implement a REPL (Read-Eval-Print Loop)
	// So, The infinite loop ensures the shell continues running indefinitely. Within the loop, we print a prompt, read user! LOLz input, and process commands until the user decides to exit.
	for {
		// TASK: Print a prompt
		// Ahemm, Display "$" to indicate the shell is ready for input 
		fmt.Print("$ ")
		
		// Read user input until newline - this captures the entire command the user types, including any arguments, until they press Enter
		command, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}
		
		// Remove leading/trailing whitespace (including newline) from the command - this ensures we can accurately compare the command against our builtins and handle it properly
		command = strings.TrimSpace(command)
		
		// Parse command and arguments with support for single quotes
		// This handles quoted strings properly, preserving spaces inside quotes
		parts := parseCommand(command)
		
		// Skip empty commands
		if len(parts) == 0 {
			continue
		}
		
		// Extract the program name (first part) and arguments (rest)
		programName := parts[0]
		args := parts[1:]
		
		// TASK: Implement exit
		// Check if user entered "exit" to terminate the shell - if the command is "exit", we break out of the loop, which will end the program
		if programName == "exit" {
			break
		} else if programName == "echo" {
			// TASK: Implement echo
			// Extract arguments after "echo" and print them to the console - this is a simple implementation of the echo command that just prints whatever follows it
			fmt.Println(strings.Join(args, " "))
		} else if programName == "type" {
			// TASK: Implement type
			// Determine if a command is a builtin or unrecognized - extract the command name after "type " and check if it's in our builtins map
			if len(args) == 0 {
				fmt.Println("type: missing argument")
				continue
			}
			
			cmdToCheck := args[0]
			
			// First check if it's a builtin
			if builtins[cmdToCheck] {
				fmt.Println(cmdToCheck + " is a shell builtin")
			} else {
				// If not a builtin, search for executable in PATH
				// exec.LookPath searches through PATH directories for an executable with that name
				path, err := exec.LookPath(cmdToCheck)
				if err == nil {
					// Found executable in PATH
					fmt.Println(cmdToCheck + " is " + path)
				} else {
					// Not found in PATH either
					fmt.Println(cmdToCheck + ": not found")
				}
			}
		} else if programName == "pwd" {
			// TASK: Implement pwd
			// Print the current working directory - os.Getwd() returns the absolute path of the current directory
			cwd, err := os.Getwd()
			if err != nil {
				fmt.Fprintln(os.Stderr, "pwd: error getting current directory:", err)
			} else {
				fmt.Println(cwd)
			}
		} else if programName == "cd" {
			// TASK: Implement cd
			// Change directory to the specified path
			if len(args) == 0 {
				fmt.Println("cd: missing argument")
				continue
			}
			
			directory := args[0]
			
			// Handle home directory expansion (~)
			if strings.HasPrefix(directory, "~") {
				homeDir, err := os.UserHomeDir()
				if err != nil {
					fmt.Println("cd: " + directory + ": No such file or directory")
					continue
				}
				// Replace ~ with the home directory path
				directory = strings.Replace(directory, "~", homeDir, 1)
			}
			
			// Try to change to the directory
			err := os.Chdir(directory)
			if err != nil {
				// Print error in the format: cd: <directory>: No such file or directory
				fmt.Println("cd: " + args[0] + ": No such file or directory")
			}
		} else {
			// TASK: Run external programs
			// Check if programName is an executable in PATH
			path, err := exec.LookPath(programName)
			if err == nil {
				// Found executable - create and run the command with arguments
				cmd := exec.Command(path, args...)
				
				// Set argv[0] to the program name the user typed (not the full path)
				// This is what real shells do - the program receives the name it was invoked with
				cmd.Args = append([]string{programName}, args...)
				
				// Inherit stdout/stderr from parent process so output displays directly
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				cmd.Stdin = os.Stdin
				
				// Execute the command
				cmd.Run()
			} else {
				// TASK: Handle invalid commands
				// Print error message for any unrecognized command - this is the default case for any command that doesn't match our builtins
				fmt.Println(programName + ": command not found")
			}
		}
	}
}

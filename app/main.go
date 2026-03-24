package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var _ = fmt.Print

func main() {
	reader := bufio.NewReader(os.Stdin)
	
	// Define builtins - strings that the shell recognizes - hehehehehe i did this with a map for O(1) lookups
	builtins := map[string]bool{
		"echo": true,
		"exit": true,
		"type": true,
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
		
		// TASK: Implement exit
		// Check if user entered "exit" to terminate the shell - if the command is "exit", we break out of the loop, which will end the program
		if command == "exit" {
			break
		} else if strings.HasPrefix(command, "echo ") {
			// TASK: Implement echo
			// Extract arguments after "echo " and print them to the console - this is a simple implementation of the echo command that just prints whatever follows it
			fmt.Println(command[5:])
		} else if strings.HasPrefix(command, "type ") {
			// TASK: Implement type
			// Determine if a command is a builtin or unrecognized - extract the command name after "type " and check if it's in our builtins map
			cmdToCheck := strings.TrimSpace(command[5:])
			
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
		} else {
			// TASK: Handle invalid commands
			// Print error message for any unrecognized command - this is the default case for any command that doesn't match our builtins
			fmt.Println(command + ": command not found")
		}
	}
}

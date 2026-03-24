package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var _ = fmt.Print

func main() {
	reader := bufio.NewReader(os.Stdin)
	
	// Define builtins
	builtins := map[string]bool{
		"echo": true,
		"exit": true,
		"type": true,
	}
	
	for {
		fmt.Print("$ ")
		command, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}
		command = strings.TrimSpace(command)
		
		if command == "exit" {
			break
		} else if strings.HasPrefix(command, "echo ") {
			fmt.Println(command[5:])
		} else if strings.HasPrefix(command, "type ") {
			cmdToCheck := strings.TrimSpace(command[5:])
			if builtins[cmdToCheck] {
				fmt.Println(cmdToCheck + " is a shell builtin")
			} else {
				fmt.Println(cmdToCheck + ": not found")
			}
		} else {
			fmt.Println(command + ": command not found")
		}
	}
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

func type_cmd(token string, commandList []string) {
	if is_builtin(token, commandList) {
		fmt.Println(token, "is a shell builtin")
	} else {
		path, err := exec.LookPath(token)
		if err != nil {
			fmt.Printf("%s: not found\n", token)
		} else {
			fmt.Printf("%s is %s\n", token, path)
		}
	}
}

func is_builtin(token string, commandList []string) bool {
	if slices.Contains(commandList, token) {
		return true
	} else {
		return false
	}
}

func echo_cmd(args []string) {
	for i, arg := range args {
		if i < len(args)-1 {
			fmt.Print(arg + " ")
		} else {
			fmt.Print(arg + "\n")
		}
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	commandList := []string{"exit", "echo", "type"}

	for {

		fmt.Print("$ ")
		termInput, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error: ", err)
			os.Exit(1)
		}

		inputTokens := strings.Fields(termInput)

		command := inputTokens[0]
		args := inputTokens[1:]

		if is_builtin(command, commandList) {
			switch command {
			case "exit":
				os.Exit(0)
			case "echo":
				echo_cmd(args)
			case "type":
				for _, arg := range args {
					type_cmd(arg, commandList)
				}
			default:
				fmt.Println(command + ": command not found")
			}
		} else {
			_, err := exec.LookPath(command)
			if err != nil {
				fmt.Println(command + ": command not found")
			} else {
				cmd := exec.Command(command, args...)
				output, err := cmd.CombinedOutput()
				if err != nil {
					fmt.Printf("%s: failed with %v", command, err)
				}

				fmt.Print(string(output))

			}
		}

	}
}

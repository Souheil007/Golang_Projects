package main

import (
	"fmt"
	"githubactivity"
	"os"
)

func main() {
	err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

}
func run(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("not enough args")
	}
	username := args[0]
	githubactivity.Ping(username)
	return fmt.Errorf("Finished")
}

package main

import (
	"fmt"
	"os"

	"github.com/rstnk/janitor/cli"
	"github.com/rstnk/janitor/transform"
)

func main() {
	input, err := cli.GetInput(os.Args[1:], os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "janitor: %v\n", err)
		os.Exit(1)
	}

	output := transform.Clean(input)
	fmt.Println(output)
}

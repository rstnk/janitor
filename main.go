package main

import (
	"fmt"
	"log"
	"os"

	"github.com/rstnk/janitor/cli"
	"github.com/rstnk/janitor/transform"
)

func main() {
	input, err := cli.GetInput(os.Args[1:], os.Stdin)
	if err != nil {
		log.Fatal(err)
	}

	output := transform.Clean(input)
	fmt.Println(output)
}

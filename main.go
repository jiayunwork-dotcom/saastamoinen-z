package main

import (
	"os"

	"saastamoinen-z/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}

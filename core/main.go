package main

import (
	"context"
	"os"

	"github.com/joansgarcia/o11y/core/cmd"
)

var version = "dev"

func main() {
	os.Exit(cmd.Execute(context.Background(), cmd.NewRoot(version)))
}

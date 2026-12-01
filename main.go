package main

import (
	"context"
	"os"

	"github.com/joansgarcia/trace/cmd"
)

// version is set at build time with -ldflags "-X main.version=<version>".
var version = "dev"

func main() {
	os.Exit(cmd.Execute(context.Background(), cmd.NewRoot(version)))
}

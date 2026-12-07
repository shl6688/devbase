package main

import (
	"fmt"
	"os"
)

const version = "0.1.0"

func main() {
	args := os.Args[1:]

	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		printHelp()
		return
	}

	switch args[0] {
	case "version":
		fmt.Printf("devbase %s\n", version)
	case "server", "build", "create", "plugin:add", "plugin:sync", "plugin:list", "plugin:debug":
		fmt.Fprintf(os.Stderr, "devbase: command %q is not implemented yet\n", args[0])
		os.Exit(1)
	default:
		fmt.Fprintf(os.Stderr, "devbase: unknown command %q\n\n", args[0])
		printHelp()
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Print(`devbase CLI (scaffold)

Usage:
  devbase <command>

Commands:
  version       Print the CLI version
  build         Build the Go server and TS client assets
  create        Create an application from templates/
  server        Run the local Go application
  plugin:add    Add a local plugin skeleton
  plugin:sync   Regenerate the Go plugin registry and client manifest
  plugin:list   List registered plugins
  plugin:debug  Inspect a plugin's client/server contribution

The command surface is defined; implementations arrive in later iterations.
`)
}

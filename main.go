package main

import (
	"context"
	"log"
	"os"

	"github.com/jahid90/composer/cmd"
	"github.com/urfave/cli/v3"
)

func newApp() *cli.Command {
	return &cli.Command{
		Name:        "composer",
		Usage:       "Compose files",
		Description: "Composes files by interpolating variables in template files.",
		Version:     "0.1.0",
		Flags:       []cli.Flag{},
		Commands:    cmd.GetSubCommands(),
	}
}

func main() {
	// Disable timestamps in log messages
	log.SetFlags(log.Flags() &^ (log.Ldate | log.Ltime))

	app := newApp()
	err := app.Run(context.Background(), os.Args)
	if err != nil {
		log.Fatal(err)
	}
}

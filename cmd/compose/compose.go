package compose

import (
	"context"
	"fmt"
	"os"

	"github.com/jahid90/composer/lib/file"
	"github.com/jahid90/composer/lib/process"
	"github.com/urfave/cli/v3"
)

// Cmd A sub-command that prints a greeting
func Cmd() *cli.Command {
	return &cli.Command{
		Name:  "compose",
		Usage: "Interpolate values into a template to compose a file",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "in",
				Usage:    "The template file",
				Required: true,
			},
			&cli.StringFlag{
				Name:     "values",
				Usage:    "The file with the values",
				Required: true,
			},
			&cli.StringFlag{
				Name:     "out",
				Usage:    "The output file",
				Required: false,
			},
			&cli.StringSliceFlag{
				Name:     "set",
				Usage:    "The value overrides",
				Required: false,
			},
		},
		Action: func(_ context.Context, cmd *cli.Command) error {

			templateFile := cmd.String("in")
			valuesFile := cmd.String("values")

			overrides, err := process.ProcessOverrides(cmd.StringSlice("set"))
			if err != nil {
				return err
			}

			processed, err := process.InterpolateFile(templateFile, valuesFile, overrides)
			if err != nil {
				return err
			}

			outFile := cmd.String("out")
			if len(outFile) != 0 {
				if err := file.WriteFile(outFile, processed); err != nil {
					return err
				}
			} else {
				w := cmd.Root().Writer
				if w == nil {
					w = os.Stdout
				}
				fmt.Fprintln(w, string(processed))
			}

			return nil
		},
	}
}

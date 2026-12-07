package main

import (
	"context"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/urfave/cli/v3"
)

func gofakeitCommand() *cli.Command {
	return &cli.Command{
		Name:        "gofakeit",
		Usage:       "gofakeit --list [function]",
		Description: "List gofakeit functions and their parameters",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:     "list",
				Usage:    "List every function, or the named function when one is given",
				Required: true,
			},
		},
		Arguments: []cli.Argument{
			&cli.StringArg{
				Name: "func",
			},
		},
		Action: listGofakeit,
	}
}

func listGofakeit(_ context.Context, cmd *cli.Command) error {
	if extra := cmd.Args().First(); extra != "" {
		return cli.Exit(fmt.Errorf("unexpected argument %q", extra), 1)
	}

	name := cmd.StringArg("func")
	names := []string{name}
	if name == "" {
		names = slices.Sorted(maps.Keys(gofakeit.FuncLookups))
	}

	if err := printLookups(cmd.Writer, names); err != nil {
		return cli.Exit(err, 1)
	}

	return nil
}

func printLookups(w io.Writer, names []string) error {
	var b strings.Builder
	for i, name := range names {
		info := gofakeit.GetFuncLookup(name)
		if info == nil {
			return fmt.Errorf("unknown gofakeit function %q", name)
		}
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(formatLookup(name, info))
	}

	_, err := io.WriteString(w, b.String())

	return err
}

func formatLookup(name string, info *gofakeit.Info) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", name)
	printField(&b, "category", info.Category)
	printField(&b, "description", info.Description)
	printField(&b, "example", info.Example)
	printField(&b, "output", info.Output)
	if len(info.Params) == 0 {
		printField(&b, "params", "none")
		return b.String()
	}

	printField(&b, "params", "")
	for _, p := range info.Params {
		fmt.Fprintf(&b, "    %s\n", formatParam(p))
	}

	return b.String()
}

func printField(b *strings.Builder, key, value string) {
	if value == "" {
		fmt.Fprintf(b, "  %s:\n", key)
		return
	}
	fmt.Fprintf(b, "  %-13s %s\n", key+":", value)
}

func formatParam(p gofakeit.Param) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s (%s) default=%q optional=%t", p.Field, p.Type, p.Default, p.Optional)
	if len(p.Options) > 0 {
		fmt.Fprintf(&b, " options=%s", strings.Join(p.Options, ","))
	}
	if p.Description != "" {
		fmt.Fprintf(&b, " - %s", p.Description)
	}

	return b.String()
}

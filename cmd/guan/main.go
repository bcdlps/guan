package main

import (
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/bcdlps/guan/cmd/guan/enum"
)

func main() {
	if len(os.Args) < 2 {
		printRootUsage(os.Stderr)
		os.Exit(2)
	}

	switch os.Args[1] {
	case "-h", "--help", "help":
		printRootUsage(os.Stdout)
	case "ge":
		if err := enum.Run(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "guan ge: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "guan: unknown subcommand %q\n\n", os.Args[1])
		printRootUsage(os.Stderr)
		os.Exit(2)
	}
}

func printRootUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  guan <command> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "  ge\tGenerate enum helper methods and reverse maps")
	fmt.Fprintln(tw, "  help\tShow this help message")
	_ = tw.Flush()
}

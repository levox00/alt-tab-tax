// Command taxfree runs one unattended command or serves a local MCP client.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/levox00/alt-tab-tax/internal/focus"
	"github.com/levox00/alt-tab-tax/internal/isolation"
)

var version = "0.3.0"

func main() {
	if len(os.Args) == 3 && os.Args[1] == "--quiet-child" {
		if err := focus.QuietChild(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, "quiet check:", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "--focus-child" {
		if err := focus.Child(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, "probe:", err)
			os.Exit(1)
		}
		return
	}
	flags := flag.NewFlagSet("taxfree", flag.ExitOnError)
	timeout := flags.Duration("timeout", 10*time.Minute, "wall time limit, e.g. 30s or 1h")
	printVersion := flags.Bool("version", false, "print version")
	mcpMode := flags.Bool("mcp", false, "serve the run_quiet tool over local stdio")
	diagnose := flags.Bool("doctor", false, "report executable and working directory without starting a child")
	quiet := flags.Bool("check-quiet", false, "verify isolation without creating a test window")
	check := flags.Bool("check", false, focus.CheckHelp)
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Alt-Tab Tax | Productivity tax evasion")
		fmt.Fprintln(flags.Output(), "Usage: taxfree [--timeout 10m] -- program [args...]")
		fmt.Fprintln(flags.Output(), isolation.Description)
		flags.PrintDefaults()
	}
	if len(os.Args) == 2 && (os.Args[1] == "--help" || os.Args[1] == "-h") {
		flags.SetOutput(os.Stdout)
	}
	flags.Parse(os.Args[1:])
	if (*diagnose || *quiet || *check || *mcpMode || *printVersion) && len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "taxfree: use --doctor, --check-quiet, --check, --version or --mcp by itself")
		os.Exit(2)
	}
	if *diagnose || *quiet {
		run := doctor
		if *quiet {
			run = focus.QuietCheck
		}
		if err := run(); err != nil {
			fmt.Fprintln(os.Stderr, "taxfree:", err)
			os.Exit(1)
		}
		return
	}
	if *check {
		if err := focus.Check(); err != nil {
			fmt.Fprintln(os.Stderr, "taxfree:", err)
			os.Exit(1)
		}
		return
	}
	if *printVersion {
		fmt.Println("taxfree", version)
		return
	}
	if *mcpMode {
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, "taxfree:", err)
			os.Exit(125)
		}
		return
	}
	if flags.NArg() == 0 || *timeout <= 0 || *timeout > 24*time.Hour {
		flags.SetOutput(os.Stderr)
		flags.Usage()
		fmt.Fprintln(os.Stderr, "Provide a program and a timeout greater than zero and at most 24h.")
		os.Exit(2)
	}
	code, err := isolation.Run(flags.Args(), *timeout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "taxfree:", err)
	}
	os.Exit(int(code))
}

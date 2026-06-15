package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/unchaptered/terraform-virtual-engine/pkg/dashboard"
	terraformmodel "github.com/unchaptered/terraform-virtual-engine/pkg/terraform"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}

	switch args[0] {
	case "parse":
		return runParse(args[1:], stdout, stderr)
	case "export":
		return runExport(args[1:], stdout, stderr)
	case "dashboard":
		return runDashboard(args[1:], stdout, stderr)
	case "help", "--help", "-h":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func runParse(args []string, stdout io.Writer, stderr io.Writer) int {
	flags := flag.NewFlagSet("parse", flag.ContinueOnError)
	flags.SetOutput(stderr)
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: tve parse <terraform-dir>")
		return 2
	}

	doc, err := terraformmodel.ParseDirectory(flags.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "parse failed: %v\n", err)
		return 1
	}

	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(doc); err != nil {
		fmt.Fprintf(stderr, "write output failed: %v\n", err)
		return 1
	}
	return 0
}

func runExport(args []string, stdout io.Writer, stderr io.Writer) int {
	terraformDir, outPath, err := parseDirectoryWithOut(args, "resources.json")
	if err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprintln(stderr, "usage: tve export <terraform-dir> --out <file>")
		return 2
	}

	if err := dashboard.Export(terraformDir, outPath); err != nil {
		fmt.Fprintf(stderr, "export failed: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "exported resources JSON: %s\n", outPath)
	return 0
}

func runDashboard(args []string, stdout io.Writer, stderr io.Writer) int {
	dashboardArgs, err := parseDashboardArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprintln(stderr, "usage: tve dashboard [terraform-dir] [--out <file>] [--addr <host:port>] [--app <dir>] [--serve=false] [--restart=false]")
		return 2
	}

	if err := dashboard.Prepare(dashboardArgs.terraformDir, dashboardArgs.outPath); err != nil {
		fmt.Fprintf(stderr, "dashboard prepare failed: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "prepared resources JSON: %s\n", dashboardArgs.outPath)
	if !dashboardArgs.serve {
		fmt.Fprintln(stdout, "dashboard serve skipped")
		return 0
	}
	if dashboardArgs.restart {
		if err := dashboard.FreeAddr(dashboardArgs.addr); err != nil {
			fmt.Fprintf(stderr, "dashboard restart failed: %v\n", err)
			return 1
		}
	}

	fmt.Fprintf(stdout, "dashboard running: http://%s\n", dashboardArgs.addr)
	if err := dashboard.Serve(context.Background(), dashboardArgs.addr, dashboardArgs.outPath, dashboardArgs.appDir); err != nil {
		fmt.Fprintf(stderr, "dashboard serve failed: %v\n", err)
		return 1
	}
	return 0
}

type dashboardArgs struct {
	terraformDir string
	outPath      string
	addr         string
	appDir       string
	serve        bool
	restart      bool
}

func parseDashboardArgs(args []string) (dashboardArgs, error) {
	parsed := dashboardArgs{
		terraformDir: defaultDemoTerraformDir(),
		outPath:      ".tve/resources.json",
		addr:         "127.0.0.1:8174",
		appDir:       "app/dashboard",
		serve:        true,
		restart:      true,
	}
	positionals := make([]string, 0, 1)
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--out":
			if i+1 >= len(args) {
				return dashboardArgs{}, fmt.Errorf("missing value for --out")
			}
			parsed.outPath = args[i+1]
			i++
		case "--addr":
			if i+1 >= len(args) {
				return dashboardArgs{}, fmt.Errorf("missing value for --addr")
			}
			parsed.addr = args[i+1]
			i++
		case "--app":
			if i+1 >= len(args) {
				return dashboardArgs{}, fmt.Errorf("missing value for --app")
			}
			parsed.appDir = args[i+1]
			i++
		case "--serve=false":
			parsed.serve = false
		case "--serve=true":
			parsed.serve = true
		case "--restart=false":
			parsed.restart = false
		case "--restart=true":
			parsed.restart = true
		default:
			positionals = append(positionals, args[i])
		}
	}

	if len(positionals) > 1 {
		return dashboardArgs{}, fmt.Errorf("expected at most one terraform directory")
	}
	if len(positionals) == 1 {
		parsed.terraformDir = positionals[0]
	}
	return parsed, nil
}

func parseDirectoryWithOut(args []string, defaultOut string) (string, string, error) {
	outPath := defaultOut
	positionals := make([]string, 0, 1)
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--out":
			if i+1 >= len(args) {
				return "", "", fmt.Errorf("missing value for --out")
			}
			outPath = args[i+1]
			i++
		default:
			positionals = append(positionals, args[i])
		}
	}

	if len(positionals) != 1 {
		return "", "", fmt.Errorf("expected exactly one terraform directory")
	}
	return positionals[0], outPath, nil
}

func defaultDemoTerraformDir() string {
	for _, candidate := range []string{
		"test/terraform/aws-vpc-basic",
		filepath.Join("..", "..", "test", "terraform", "aws-vpc-basic"),
	} {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return "test/terraform/aws-vpc-basic"
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: tve <command> [args]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  parse <terraform-dir>                 Print resources JSON to stdout")
	fmt.Fprintln(w, "  export <terraform-dir> --out <file>   Write resources JSON to file")
	fmt.Fprintln(w, "  dashboard [terraform-dir] [--out <file>] [--addr <host:port>]  Run dashboard with restart")
}

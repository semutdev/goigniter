// Command goigniter creates new GoIgniter projects.
//
//	go install github.com/semutdev/goigniter/cmd/goigniter@latest
//	goigniter new myapp
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const usage = `GoIgniter CLI

Usage:
  goigniter new <name> [flags]   Create a new project in ./<name>
  goigniter version              Print the CLI version
  goigniter help                 Show this help

Flags for "new":
  --module    Go module path (default: <name>)
  --db        Database: sqlite or mysql (default: sqlite)
  --db-host   MySQL host (default: 127.0.0.1)
  --db-port   MySQL port (default: 3306)
  --db-user   MySQL user (default: root)
  --db-pass   MySQL password
  --db-name   MySQL database name (default: <name>)
  --skip-tidy Do not run "go mod tidy" after generating
`

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return nil
	}

	switch args[0] {
	case "new":
		return runNew(args[1:], stdin, stdout)
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, "goigniter", cliVersion())
		return nil
	case "help", "--help", "-h":
		fmt.Fprint(stdout, usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q (run \"goigniter help\")", args[0])
	}
}

func runNew(args []string, stdin io.Reader, stdout io.Writer) error {
	var opts Options
	var skipTidy bool

	fs := flag.NewFlagSet("new", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&opts.Module, "module", "", "")
	fs.StringVar(&opts.DB, "db", "sqlite", "")
	fs.StringVar(&opts.DBHost, "db-host", "", "")
	fs.StringVar(&opts.DBPort, "db-port", "", "")
	fs.StringVar(&opts.DBUser, "db-user", "", "")
	fs.StringVar(&opts.DBPass, "db-pass", "", "")
	fs.StringVar(&opts.DBName, "db-name", "", "")
	fs.StringVar(&opts.Local, "local", "", "") // framework development only
	fs.BoolVar(&skipTidy, "skip-tidy", false, "")

	// Accept the name before or after the flags.
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		opts.Name, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w\n\n%s", err, usage)
	}
	if opts.Name == "" {
		opts.Name = fs.Arg(0)
	}
	if opts.Name == "" {
		opts.Name = prompt(stdin, stdout, "Project name: ")
	}
	if opts.Name == "" {
		return fmt.Errorf("project name is required\n\n%s", usage)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	opts.Dir = cwd

	dir, err := Scaffold(opts)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Created %s\n", dir)

	if !skipTidy {
		fmt.Fprintln(stdout, "Downloading dependencies (go mod tidy)...")
		if err := goModTidy(dir, stdout); err != nil {
			fmt.Fprintf(stdout, "\nCould not run \"go mod tidy\": %v\nRun it yourself inside %s before starting the app.\n", err, opts.Name)
		}
	}

	rel, err := filepath.Rel(cwd, dir)
	if err != nil {
		rel = dir
	}
	fmt.Fprintf(stdout, `
Done! Start your app:

  cd %s
  go run .

Then open http://localhost:8080 and log in as admin@admin.com.
The admin password is printed in the console on the first run.
`, rel)
	return nil
}

func prompt(stdin io.Reader, stdout io.Writer, label string) string {
	fmt.Fprint(stdout, label)
	line, _ := bufio.NewReader(stdin).ReadString('\n')
	return strings.TrimSpace(line)
}

func goModTidy(dir string, out io.Writer) error {
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = dir
	cmd.Stdout = out
	cmd.Stderr = out
	return cmd.Run()
}

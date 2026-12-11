// Command airlock is an MCP gateway with login, permissions, audit and rate limits.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"syscall"

	"github.com/raven-clown/airlock/internal/config"
)

var version = "dev"

// readBuildInfo is debug.ReadBuildInfo, behind a variable so tests can fake it.
var readBuildInfo = debug.ReadBuildInfo

const usage = `usage: airlock <command>

commands:
  serve          run the gateway (--config file, --stdio for one local client)
  migrate        apply database migrations and exit (--config file)
  bootstrap-key  issue a new bootstrap admin key in the store (--config file)
  keys new       print a new API key and its config file entry (--name n, --group g)
  version        print the version
  help           show this help
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr, config.OSEnv())
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, env config.Env) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "serve":
		return serve(ctx, args[1:], stdin, stdout, stderr, env)
	case "migrate":
		return migrate(ctx, args[1:], stdout, stderr, env)
	case "bootstrap-key":
		return bootstrapKey(ctx, args[1:], stdout, stderr, env)
	case "keys":
		return keysNew(args[1:], stdout, stderr)
	case "version":
		_, _ = fmt.Fprint(stdout, versionText())
		return 0
	case "help", "-h", "--help":
		_, _ = fmt.Fprint(stdout, usage)
		return 0
	default:
		_, _ = fmt.Fprintf(stderr, "unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}

// versionText is the output of airlock version: the version, the commit it was built from
// when the build recorded one, and the Go version.
func versionText() string {
	out := fmt.Sprintf("airlock %s\n", version)
	if info, ok := readBuildInfo(); ok {
		var revision string
		var modified bool
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				revision = s.Value
			case "vcs.modified":
				modified = s.Value == "true"
			}
		}
		if revision != "" {
			if len(revision) > 7 {
				revision = revision[:7]
			}
			if modified {
				revision += " (modified)"
			}
			out += fmt.Sprintf("commit: %s\n", revision)
		}
	}
	return out + fmt.Sprintf("go: %s\n", runtime.Version())
}

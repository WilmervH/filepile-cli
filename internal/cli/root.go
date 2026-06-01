package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/wilmervh/filepile-cli/internal/client"
	"github.com/wilmervh/filepile-cli/internal/config"
)

var serverFlag string

var rootCmd = &cobra.Command{
	Use:           "filepile",
	Short:         "Command-line client for a FilePile server",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&serverFlag, "server", "", "FilePile server URL (overrides FILEPILE_URL and config file)")
}

var errNoServer = errors.New("no server configured: set FILEPILE_URL, pass --server, or run `filepile config set server <url>`")

// resolveClient builds a client using the standard precedence chain. Commands
// call this from RunE so missing config becomes a clean error, not a panic.
func resolveClient() (*client.Client, error) {
	url, _, err := config.Resolve(serverFlag)
	if err != nil {
		return nil, err
	}
	if url == "" {
		return nil, errNoServer
	}
	return client.New(url), nil
}

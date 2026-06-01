package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/wilmervh/filepile-cli/internal/config"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Read or write CLI configuration",
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a config value (key: server)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key, value := args[0], args[1]
		if key != "server" {
			return fmt.Errorf("unknown key %q (supported: server)", key)
		}
		f, err := config.Load()
		if err != nil {
			return err
		}
		f.Server = value
		if err := config.Save(f); err != nil {
			return err
		}
		p, _ := config.Path()
		fmt.Printf("wrote %s = %s to %s\n", key, value, p)
		return nil
	},
}

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Get a resolved config value with its source (key: server)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if args[0] != "server" {
			return fmt.Errorf("unknown key %q (supported: server)", args[0])
		}
		v, src, err := config.Resolve(serverFlag)
		if err != nil {
			return err
		}
		if v == "" {
			fmt.Println("(unset)")
			return nil
		}
		fmt.Printf("%s (source: %s)\n", v, src)
		return nil
	},
}

var configPathCmd = &cobra.Command{
	Use:   "path",
	Short: "Print the config file path",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		p, err := config.Path()
		if err != nil {
			return err
		}
		fmt.Println(p)
		return nil
	},
}

func init() {
	configCmd.AddCommand(configSetCmd, configGetCmd, configPathCmd)
	rootCmd.AddCommand(configCmd)
}

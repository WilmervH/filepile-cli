package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var uploadCmd = &cobra.Command{
	Use:   "upload <path>",
	Short: "Upload a file and print its share URL",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := resolveClient()
		if err != nil {
			return err
		}
		res, err := c.Upload(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		fmt.Printf("fileId: %s\n", res.FileID)
		fmt.Printf("share:  %s/api/download/%s\n", c.BaseURL(), res.FileID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(uploadCmd)
}

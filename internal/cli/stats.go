package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show statistics for the FilePile instance",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := resolveClient()
		if err != nil {
			return err
		}
		s, err := c.Stats(cmd.Context())
		if err != nil {
			return err
		}
		fmt.Printf("uploads:      %d\n", s.UploadCount)
		fmt.Printf("downloads:    %d\n", s.DownloadCount)
		fmt.Printf("downloaded:   %.2f MB\n", s.DownloadedMB)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statsCmd)
}

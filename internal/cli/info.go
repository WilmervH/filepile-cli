package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info <fileId>",
	Short: "Show metadata for a file",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := resolveClient()
		if err != nil {
			return err
		}
		info, err := c.Info(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		fmt.Printf("filename:    %s\n", info.Filename)
		fmt.Printf("size:        %s\n", humanBytes(info.Size))
		fmt.Printf("uploaded:    %s\n", info.UploadDate)
		fmt.Printf("expires in:  %s\n", expiresIn(info.Expiring))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(infoCmd)
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB (%d B)", float64(n)/float64(div), "KMGTPE"[exp], n)
}

func expiresIn(ms int64) string {
	if ms <= 0 {
		return "expired"
	}
	d := time.Duration(ms) * time.Millisecond
	d = d.Round(time.Second)
	return d.String()
}

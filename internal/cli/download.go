package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var (
	downloadOutput string
	downloadForce  bool
)

var downloadCmd = &cobra.Command{
	Use:   "download <fileId>",
	Short: "Download a file by id",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := resolveClient()
		if err != nil {
			return err
		}
		fileID := args[0]
		dl, err := c.Download(cmd.Context(), fileID)
		if err != nil {
			return err
		}
		defer dl.Body.Close()

		// Fall back to /api/info when Content-Disposition is missing.
		name := dl.Filename
		if name == "" {
			info, err := c.Info(cmd.Context(), fileID)
			if err != nil {
				return fmt.Errorf("resolve filename: %w", err)
			}
			name = info.Filename
		}
		if name == "" {
			name = fileID
		}

		dest, err := resolveDest(downloadOutput, name)
		if err != nil {
			return err
		}
		if !downloadForce {
			if _, err := os.Stat(dest); err == nil {
				return fmt.Errorf("%s already exists (use --force to overwrite)", dest)
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}

		out, err := os.Create(dest)
		if err != nil {
			return err
		}

		var reader io.Reader = dl.Body
		if dl.ContentLength > 0 {
			reader = &progressReader{r: dl.Body, total: dl.ContentLength, dest: filepath.Base(dest)}
		}
		if _, err := io.Copy(out, reader); err != nil {
			out.Close()
			return err
		}
		if err := out.Close(); err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr) // newline after progress
		fmt.Printf("saved: %s\n", dest)
		return nil
	},
}

func init() {
	downloadCmd.Flags().StringVarP(&downloadOutput, "output", "o", "", "output path (file or directory)")
	downloadCmd.Flags().BoolVar(&downloadForce, "force", false, "overwrite existing file")
	rootCmd.AddCommand(downloadCmd)
}

// resolveDest mirrors curl's -o semantics: if the path is an existing
// directory, save under it using the server-provided name; otherwise treat the
// path as the literal destination filename.
func resolveDest(output, name string) (string, error) {
	if output == "" {
		return name, nil
	}
	if fi, err := os.Stat(output); err == nil && fi.IsDir() {
		return filepath.Join(output, name), nil
	}
	return output, nil
}

type progressReader struct {
	r       io.Reader
	read    int64
	total   int64
	dest    string
	lastPct int
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	if n > 0 {
		p.read += int64(n)
		pct := int(p.read * 100 / p.total)
		if pct != p.lastPct {
			p.lastPct = pct
			fmt.Fprintf(os.Stderr, "\r%s: %d%% (%d/%d B)", p.dest, pct, p.read, p.total)
		}
	}
	return n, err
}

package rev

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/mohammad-kh1/go-coreutils/internal/fileutil"
	"github.com/mohammad-kh1/go-coreutils/internal/version"
	"github.com/spf13/cobra"
)

const help = `Usage: rev [OPTION]... [FILE]...
Reverse lines characterwise.

With no FILE, or when FILE is -, read standard input.

  -V, --version  output version information and exit
      --help     display this help and exit

For more details see rev(1).
`

// NewCommand builds the cobra command for rev.
func NewCommand() *cobra.Command {
	var showVersion bool

	cmd := &cobra.Command{
		Use:   "rev [OPTION]... [FILE]...",
		Short: "Reverse lines characterwise.",
		Long:  help,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Println(version.Version)
				return
			}

			out := bufio.NewWriter(os.Stdout)
			defer out.Flush()

			ok := fileutil.Each("rev", args, func(r io.Reader) {
				if err := Write(out, r); err != nil {
					fmt.Fprintf(os.Stderr, "rev: read error: %v\n", err)
				}
			})
			if !ok {
				out.Flush()
				os.Exit(1)
			}
		},
	}

	cmd.Flags().BoolVarP(&showVersion, "version", "V", false, "output version information and exit")
	return cmd
}

// Reverse returns s with its characters in reverse order.
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Write copies r to w, reversing every line.
func Write(w io.Writer, r io.Reader) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		if _, err := fmt.Fprintln(w, Reverse(scanner.Text())); err != nil {
			return err
		}
	}
	return scanner.Err()
}

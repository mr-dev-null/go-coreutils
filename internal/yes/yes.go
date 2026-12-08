package yes

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mohammad-kh1/go-coreutils/internal/version"
	"github.com/spf13/cobra"
)

const bufSize = 32 * 1024

const help = `Usage: yes [STRING]... or:  yes OPTION
Repeatedly output a line with all specified STRING(s), or 'y'.

      --help        display this help and exit
      --version     output version information and exit

GNU coreutils online help: <https://www.gnu.org/software/coreutils/>
Full documentation <https://www.gnu.org/software/coreutils/yes>
or available locally via: info '(coreutils) yes invocation'`

// Fill returns a buffer containing as many copies of line as fit in size
// bytes. At least one copy is always returned.
func Fill(line string, size int) []byte {
	if len(line) > size {
		return []byte(line)
	}
	buf := make([]byte, 0, size)
	for len(buf)+len(line) <= size {
		buf = append(buf, line...)
	}
	return buf
}

// Write repeats line on w until w returns an error.
func Write(w io.Writer, line string) error {
	buf := Fill(line+"\n", bufSize)
	for {
		if _, err := w.Write(buf); err != nil {
			return err
		}
	}
}

// NewCommand builds the cobra command for yes.
func NewCommand() *cobra.Command {
	var showVersion bool

	cmd := &cobra.Command{
		Use:   "yes [STRING]...",
		Short: "Repeatedly output a line with all specified STRING(s), or 'y'.",
		Long:  help,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Println(version.Version)
				return
			}

			line := "y"
			if len(args) > 0 {
				line = strings.Join(args, " ")
			}
			if err := Write(os.Stdout, line); err != nil {
				os.Exit(1)
			}
		},
	}

	cmd.Flags().BoolVarP(&showVersion, "version", "v", false, "output version information and exit")
	return cmd
}

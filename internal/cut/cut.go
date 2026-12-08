package cut

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mohammad-kh1/go-coreutils/internal/errors"
	"github.com/mohammad-kh1/go-coreutils/internal/fileutil"
	"github.com/mohammad-kh1/go-coreutils/internal/version"
	"github.com/spf13/cobra"
)

const help = `Usage: cut OPTION... [FILE]...
Print selected parts of lines from each FILE to standard output.

With no FILE, or when FILE is -, read standard input.

Mandatory arguments to long options are mandatory for short options too.
  -b, --bytes=LIST        select only these bytes
  -c, --characters=LIST   select only these characters
  -d, --delimiter=DELIM   use DELIM instead of TAB for field delimiter
  -f, --fields=LIST       select only these fields;  also print any line
                            that contains no delimiter character, unless
                            the -s option is specified
  -n                      (ignored)
      --complement        complement the set of selected bytes, characters
                            or fields
  -s, --only-delimited    do not print lines not containing delimiters
      --output-delimiter=STRING  use STRING as the output delimiter
                            the default is to use the input delimiter
  -z, --zero-terminated   line delimiter is NUL, not newline
      --help        display this help and exit
      --version     output version information and exit

Use one, and only one of -b, -c or -f.  Each LIST is made up of one
range, or many ranges separated by commas.  Selected input is written
in the same order that it is read, and is written exactly once.
Each range is one of:

  N     N'th byte, character or field, counted from 1
  N-    from N'th byte, character or field, to end of line
  N-M   from N'th to M'th (included) byte, character or field
  -M    from first to M'th (included) byte, character or field

GNU coreutils online help: <https://www.gnu.org/software/coreutils/>
Full documentation <https://www.gnu.org/software/coreutils/cut>
or available locally via: info '(coreutils) cut invocation'`

// NewCommand builds the cobra command for cut.
func NewCommand() *cobra.Command {
	var (
		delimiter   string
		field       int
		showVersion bool
	)

	cmd := &cobra.Command{
		Use:   "cut OPTION... [FILE]...",
		Short: "Print selected parts of lines from each FILE to standard output.",
		Long:  help,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Println(version.Version)
				return
			}
			if field <= 0 {
				errors.CutFieldError("cut")
				os.Exit(1)
			}
			if len(delimiter) > 1 {
				errors.CutDelimiterError("cut")
				os.Exit(1)
			}

			out := bufio.NewWriterSize(os.Stdout, 1<<20)
			defer out.Flush()

			ok := fileutil.Each("cut", args, func(r io.Reader) {
				if err := Write(out, r, delimiter, field); err != nil {
					fmt.Fprintf(os.Stderr, "cut: read error: %v\n", err)
				}
			})
			if !ok {
				out.Flush()
				os.Exit(1)
			}
		},
	}

	cmd.Flags().StringVarP(&delimiter, "delimiter", "d", "\t", "use DELIM instead of TAB for field delimiter")
	cmd.Flags().IntVarP(&field, "fields", "f", 0, "select only these fields")
	cmd.Flags().BoolVarP(&showVersion, "version", "v", false, "output version information and exit")
	return cmd
}

// Write copies r to w one line at a time, keeping only the selected field.
// Lines that do not contain the delimiter, or that do not have the requested
// field, are written unchanged or skipped respectively.
func Write(w io.Writer, r io.Reader, delimiter string, field int) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		// GNU cut prints lines that contain no delimiter unchanged, and an
		// empty delimiter selects nothing.
		if delimiter == "" || !strings.Contains(line, delimiter) {
			if _, err := fmt.Fprintln(w, line); err != nil {
				return err
			}
			continue
		}
		fields := strings.Split(line, delimiter)
		if field > len(fields) {
			continue
		}
		if _, err := fmt.Fprintln(w, fields[field-1]); err != nil {
			return err
		}
	}
	return scanner.Err()
}

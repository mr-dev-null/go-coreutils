package basename

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/mohammad-kh1/go-coreutils/internal/version"
	"github.com/spf13/cobra"
)

const help = `Usage: basename NAME [SUFFIX]
  or:  basename OPTION... NAME...
Print NAME with any leading directory components removed.
If specified, also remove a trailing SUFFIX.

Mandatory arguments to long options are mandatory for short options too.
  -a, --multiple       support multiple arguments and treat each as a NAME
  -s, --suffix=SUFFIX  remove a trailing SUFFIX; implies -a
  -z, --zero           end each output line with NUL, not newline
      --help        display this help and exit
      --version     output version information and exit

Examples:
  basename /usr/bin/sort          -> "sort"
  basename include/stdio.h .h     -> "stdio"
  basename -s .h include/stdio.h  -> "stdio"
  basename -a any/str1 any/str2   -> "str1" followed by "str2"

GNU coreutils online help: <https://www.gnu.org/software/coreutils/>
Full documentation <https://www.gnu.org/software/coreutils/basename>
or available locally via: info '(coreutils) basename invocation'`

// Base returns name with any leading directory components and trailing
// slashes removed. The special names "" and "/" are returned unchanged.
func Base(name string) string {
	if name == "" {
		return ""
	}
	for len(name) > 1 && strings.HasSuffix(name, "/") {
		name = strings.TrimSuffix(name, "/")
	}
	if name == "/" {
		return "/"
	}
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	return name
}

// StripSuffix removes suffix from the end of name. It leaves name untouched
// when it does not end in suffix or when removing it would produce an empty
// string.
func StripSuffix(name, suffix string) string {
	if suffix != "" && len(name) > len(suffix) && strings.HasSuffix(name, suffix) {
		return name[:len(name)-len(suffix)]
	}
	return name
}

// NewCommand builds the cobra command for basename.
func NewCommand() *cobra.Command {
	var (
		multiple    bool
		suffix      string
		zero        bool
		showVersion bool
	)

	cmd := &cobra.Command{
		Use:   "basename NAME [SUFFIX]",
		Short: "Print NAME with any leading directory components removed.",
		Long:  help,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Println(version.Version)
				return
			}
			if len(args) == 0 {
				fmt.Fprint(os.Stderr, "basename: missing operand\nTry 'basename --help' for more information.\n")
				os.Exit(1)
			}

			// -s and -a both treat every operand as a NAME.
			if suffix != "" {
				multiple = true
			}
			if !multiple {
				switch len(args) {
				case 1:
				case 2:
					suffix, args = args[1], args[:1]
				default:
					fmt.Fprintf(os.Stderr, "basename: extra operand '%s'\nTry 'basename --help' for more information.\n", args[2])
					os.Exit(1)
				}
			}

			terminator := byte('\n')
			if zero {
				terminator = 0
			}

			out := bufio.NewWriter(os.Stdout)
			defer out.Flush()
			for _, name := range args {
				out.WriteString(StripSuffix(Base(name), suffix))
				out.WriteByte(terminator)
			}
		},
	}

	cmd.Flags().BoolVarP(&multiple, "multiple", "a", false, "support multiple arguments and treat each as a NAME")
	cmd.Flags().StringVarP(&suffix, "suffix", "s", "", "remove a trailing SUFFIX; implies -a")
	cmd.Flags().BoolVarP(&zero, "zero", "z", false, "end each output line with NUL, not newline")
	cmd.Flags().BoolVarP(&showVersion, "version", "v", false, "output version information and exit")
	return cmd
}

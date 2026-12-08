package tty

/*
#include <unistd.h>

static int stdin_is_tty(void) {
	return isatty(STDIN_FILENO);
}

static const char *stdin_tty_name(void) {
	return ttyname(STDIN_FILENO);
}
*/
import "C"

import (
	"fmt"
	"os"

	"github.com/mohammad-kh1/go-coreutils/internal/version"
	"github.com/spf13/cobra"
)

const help = `Usage: tty [OPTION]...
Print the file name of the terminal connected to standard input.

  -s, --silent, --quiet   print nothing, only return an exit status
      --help        display this help and exit
      --version     output version information and exit

GNU coreutils online help: <https://www.gnu.org/software/coreutils/>
Full documentation <https://www.gnu.org/software/coreutils/tty>
or available locally via: info '(coreutils) tty invocation'`

// Name reports whether standard input is a terminal and, if so, its name.
func Name() (string, bool) {
	if C.stdin_is_tty() == 0 {
		return "", false
	}
	name := C.stdin_tty_name()
	if name == nil {
		return "", false
	}
	return C.GoString(name), true
}

// NewCommand builds the cobra command for tty.
func NewCommand() *cobra.Command {
	var (
		showVersion bool
		silent      bool
	)

	cmd := &cobra.Command{
		Use:   "tty [OPTION]...",
		Short: "Print the file name of the terminal connected to standard input.",
		Long:  help,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Println(version.Version)
				return
			}

			name, ok := Name()
			if silent {
				if !ok {
					os.Exit(1)
				}
				return
			}
			if !ok {
				fmt.Println("not a tty")
				os.Exit(1)
			}
			fmt.Println(name)
		},
	}

	cmd.Flags().BoolVarP(&showVersion, "version", "v", false, "output version information and exit")
	cmd.Flags().BoolVarP(&silent, "silent", "s", false, "print nothing, only return an exit status")
	return cmd
}

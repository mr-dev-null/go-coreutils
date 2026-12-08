package hostid

/*
#include <unistd.h>

static unsigned long get_hostid(void) {
	return gethostid();
}
*/
import "C"

import (
	"fmt"

	"github.com/mohammad-kh1/go-coreutils/internal/version"
	"github.com/spf13/cobra"
)

const help = `Usage: hostid [OPTION]
Print the numeric identifier (in hexadecimal) for the current host.

      --help        display this help and exit
      --version     output version information and exit

GNU coreutils online help: <https://www.gnu.org/software/coreutils/>
Full documentation <https://www.gnu.org/software/coreutils/hostid>
or available locally via: info '(coreutils) hostid invocation'`

// Value returns the 32-bit host identifier reported by gethostid(3).
func Value() uint32 {
	return uint32(C.get_hostid())
}

// NewCommand builds the cobra command for hostid.
func NewCommand() *cobra.Command {
	var showVersion bool

	cmd := &cobra.Command{
		Use:   "hostid",
		Short: "Print the numeric identifier (in hexadecimal) for the current host.",
		Long:  help,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Println(version.Version)
				return
			}
			fmt.Printf("%08x\n", Value())
		},
	}

	cmd.Flags().BoolVarP(&showVersion, "version", "v", false, "output version information and exit")
	return cmd
}

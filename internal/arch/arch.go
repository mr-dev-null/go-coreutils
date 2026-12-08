package arch

import (
	"fmt"
	"runtime"

	"github.com/mohammad-kh1/go-coreutils/internal/version"
	"github.com/spf13/cobra"
)

const help = `Print machine architecture.

      --help        display this help and exit
      --version     output version information and exit

GNU coreutils online help: <https://www.gnu.org/software/coreutils/>
Full documentation <https://www.gnu.org/software/coreutils/arch>
or available locally via: info '(coreutils) arch invocation'`

// machine maps Go's GOARCH values to the names used by GNU coreutils.
var machine = map[string]string{
	"386":      "i686",
	"amd64":    "x86_64",
	"arm":      "arm",
	"arm64":    "aarch64",
	"mips":     "mips",
	"mipsle":   "mipsel",
	"mips64":   "mips64",
	"mips64le": "mips64el",
	"ppc64":    "ppc64",
	"ppc64le":  "ppc64le",
	"riscv64":  "riscv64",
	"s390x":    "s390x",
}

// Name returns the GNU name of the architecture this binary was built for.
func Name() string {
	if name, ok := machine[runtime.GOARCH]; ok {
		return name
	}
	return runtime.GOARCH
}

// NewCommand builds the cobra command for arch.
func NewCommand() *cobra.Command {
	var showVersion bool

	cmd := &cobra.Command{
		Use:   "arch",
		Short: "Print machine architecture.",
		Long:  help,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Println(version.Version)
				return
			}
			fmt.Println(Name())
		},
	}

	cmd.Flags().BoolVarP(&showVersion, "version", "v", false, "output version information and exit")
	return cmd
}

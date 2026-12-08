package whoami

import (
	"fmt"
	"os"
	"os/user"

	"github.com/mohammad-kh1/go-coreutils/internal/version"
	"github.com/spf13/cobra"
)

const help = `Usage: whoami [OPTION]...
Print the user name associated with the current effective user ID.
Same as id -un.

      --help        display this help and exit
      --version     output version information and exit

GNU coreutils online help: <https://www.gnu.org/software/coreutils/>
Full documentation <https://www.gnu.org/software/coreutils/whoami>
or available locally via: info '(coreutils) whoami invocation'`

// Name returns the login name of the current effective user.
func Name() (string, error) {
	current, err := user.Current()
	if err != nil {
		return "", err
	}
	return current.Username, nil
}

// NewCommand builds the cobra command for whoami.
func NewCommand() *cobra.Command {
	var showVersion bool

	cmd := &cobra.Command{
		Use:   "whoami [OPTION]...",
		Short: "Print the user name associated with the current effective user ID.",
		Long:  help,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Println(version.Version)
				return
			}

			name, err := Name()
			if err != nil {
				fmt.Fprintf(os.Stderr, "whoami: %v\n", err)
				os.Exit(1)
			}
			fmt.Println(name)
		},
	}

	cmd.Flags().BoolVarP(&showVersion, "version", "v", false, "output version information and exit")
	return cmd
}

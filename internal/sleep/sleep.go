package sleep

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/mohammad-kh1/go-coreutils/internal/version"
	"github.com/spf13/cobra"
)

const help = `Usage: sleep NUMBER[SUFFIX]...
  or:  sleep OPTION
Pause for NUMBER seconds, where NUMBER is an integer or floating-point.
SUFFIX may be 's', 'm', 'h', or 'd', for seconds, minutes, hours, days.
With multiple arguments, pause for the sum of their values.

      --help        display this help and exit
      --version     output version information and exit

Report bugs to: bug-coreutils@gnu.org
GNU coreutils home page: <https://www.gnu.org/software/coreutils/>
General help using GNU software: <https://www.gnu.org/gethelp/>
Full documentation <https://www.gnu.org/software/coreutils/sleep>
or available locally via: info '(coreutils) sleep invocation'`

// ParseInterval converts one NUMBER[SUFFIX] argument to a duration.
func ParseInterval(arg string) (time.Duration, error) {
	if arg == "" {
		return 0, fmt.Errorf("invalid time interval %q", arg)
	}

	multiplier := time.Second
	number := arg

	switch arg[len(arg)-1] {
	case 's', 'S':
		number = arg[:len(arg)-1]
	case 'm', 'M':
		number = arg[:len(arg)-1]
		multiplier = time.Minute
	case 'h', 'H':
		number = arg[:len(arg)-1]
		multiplier = time.Hour
	case 'd', 'D':
		number = arg[:len(arg)-1]
		multiplier = 24 * time.Hour
	}

	value, err := strconv.ParseFloat(number, 64)
	if err != nil || value < 0 {
		return 0, fmt.Errorf("invalid time interval %q", arg)
	}
	return time.Duration(value * float64(multiplier)), nil
}

// NewCommand builds the cobra command for sleep.
func NewCommand() *cobra.Command {
	var showVersion bool

	cmd := &cobra.Command{
		Use:   "sleep NUMBER[SUFFIX]...",
		Short: "Pause for NUMBER seconds, where NUMBER is an integer or floating-point.",
		Long:  help,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Println(version.Version)
				return
			}

			var total time.Duration
			for _, arg := range args {
				interval, err := ParseInterval(arg)
				if err != nil {
					fmt.Fprintf(os.Stderr, "sleep: %v\n", err)
					os.Exit(1)
				}
				total += interval
			}
			time.Sleep(total)
		},
	}

	cmd.Flags().BoolVarP(&showVersion, "version", "v", false, "output version information and exit")
	return cmd
}

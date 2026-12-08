package id

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
	"strings"

	"github.com/mohammad-kh1/go-coreutils/internal/version"
	"github.com/spf13/cobra"
)

const help = `Usage: id [OPTION]... [USER]...
Print user and group information for each specified USER,
or (when USER omitted) for the current process.

  -a              ignore, for compatibility with other versions
  -Z, --context   print only the security context of the process
  -g, --group     print only the effective group ID
  -G, --groups    print all group IDs
  -n, --name      print a name instead of a number, for -u,-g,-G
  -r, --real      print the real ID instead of the effective ID, with -u,-g,-G
  -u, --user      print only the effective user ID
  -z, --zero      delimit entries with NUL characters, not whitespace;
                    not permitted in default format
      --help        display this help and exit
      --version     output version information and exit

Without any OPTION, print some useful set of identified information.

Report bugs to: bug-coreutils@gnu.org
GNU coreutils home page: <https://www.gnu.org/software/coreutils/>
General help using GNU software: <https://www.gnu.org/gethelp/>
Full documentation <https://www.gnu.org/software/coreutils/id>
or available locally via: info '(coreutils) id invocation'`

// options holds the command-line flags for id.
type options struct {
	onlyUID      bool
	onlyGID      bool
	allGroups    bool
	printName    bool
	printReal    bool
	useZero      bool
	ignoreA      bool
	printContext bool
}

// Info is the identity information id prints for one user.
type Info struct {
	RealUID          int
	EffectiveUID     int
	RealGID          int
	EffectiveGID     int
	Username         string
	PrimaryGroup     string
	SupplementalGIDs []string
}

// NewCommand builds the cobra command for id.
func NewCommand() *cobra.Command {
	var (
		opt         options
		showVersion bool
	)

	cmd := &cobra.Command{
		Use:   "id [OPTION]... [USER]...",
		Short: "Print user and group information.",
		Long:  help,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Println(version.Version)
				return
			}
			run(args, opt)
		},
	}

	flags := cmd.Flags()
	flags.BoolVarP(&opt.onlyUID, "user", "u", false, "print only the effective user ID")
	flags.BoolVarP(&opt.onlyGID, "group", "g", false, "print only the effective group ID")
	flags.BoolVarP(&opt.allGroups, "groups", "G", false, "print all group IDs")
	flags.BoolVarP(&opt.printName, "name", "n", false, "print a name instead of a number, for -u,-g,-G")
	flags.BoolVarP(&opt.printReal, "real", "r", false, "print the real ID instead of the effective ID, with -u,-g,-G")
	flags.BoolVarP(&opt.useZero, "zero", "z", false, "delimit entries with NUL characters, not whitespace")
	flags.BoolVarP(&opt.ignoreA, "a", "a", false, "ignore, for compatibility with other versions")
	flags.BoolVarP(&opt.printContext, "context", "Z", false, "print only the security context of the process")
	flags.BoolVarP(&showVersion, "version", "v", false, "output version information and exit")
	return cmd
}

func run(users []string, opt options) {
	choices := 0
	for _, selected := range []bool{opt.onlyUID, opt.onlyGID, opt.allGroups, opt.printContext} {
		if selected {
			choices++
		}
	}
	if choices > 1 {
		fmt.Fprintln(os.Stderr, `id: cannot print "only" of more than one choice`)
		os.Exit(1)
	}
	if choices == 0 && (opt.printName || opt.printReal) {
		fmt.Fprintln(os.Stderr, "id: printing only names or real IDs requires -u, -g, or -G")
		os.Exit(1)
	}

	if len(users) == 0 {
		printInfo("", opt)
		return
	}
	for _, name := range users {
		printInfo(name, opt)
	}
}

func printInfo(username string, opt options) {
	info, err := lookup(username)
	if err != nil {
		fmt.Fprintf(os.Stderr, "id: cannot find name for user %s: %v\n", username, err)
		return
	}

	singleOutput := opt.onlyUID || opt.onlyGID || opt.allGroups || opt.printContext
	if !singleOutput && opt.useZero {
		fmt.Fprintln(os.Stderr, "id: cannot output default format and use --zero at the same time")
		os.Exit(1)
	}

	switch {
	case opt.onlyUID:
		fmt.Println(userID(info, opt))
	case opt.onlyGID:
		fmt.Println(groupID(info, opt))
	case opt.allGroups:
		delimiter := " "
		if opt.useZero {
			delimiter = "\x00"
		}
		fmt.Println(allGroupIDs(info, opt.printName, delimiter))
	case opt.printContext:
		// Contexts are not portable through os/user; report the unconfined
		// label used by most Linux systems.
		fmt.Println("unconfined_u:unconfined_r:unconfined_t:s0")
	default:
		fmt.Println(defaultFormat(info))
	}
}

func lookup(username string) (*Info, error) {
	info := &Info{}

	if username == "" {
		info.RealUID = os.Getuid()
		info.EffectiveUID = os.Geteuid()
		info.RealGID = os.Getgid()
		info.EffectiveGID = os.Getegid()

		u, err := user.LookupId(strconv.Itoa(info.RealUID))
		if err != nil {
			info.Username = strconv.Itoa(info.RealUID)
		} else {
			info.Username = u.Username
		}

		g, err := user.LookupGroupId(strconv.Itoa(info.RealGID))
		if err != nil {
			info.PrimaryGroup = strconv.Itoa(info.RealGID)
		} else {
			info.PrimaryGroup = g.Name
		}

		gids, err := os.Getgroups()
		if err != nil {
			return nil, fmt.Errorf("could not get supplemental groups: %w", err)
		}
		supplementary := make([]string, len(gids))
		for i, gid := range gids {
			supplementary[i] = strconv.Itoa(gid)
		}
		info.SupplementalGIDs = mergeGroups(strconv.Itoa(info.EffectiveGID), supplementary)
		return info, nil
	}

	u, err := user.Lookup(username)
	if err != nil {
		return nil, fmt.Errorf("no such user: %s", username)
	}

	uid, _ := strconv.Atoi(u.Uid)
	gid, _ := strconv.Atoi(u.Gid)

	info.RealUID = uid
	info.EffectiveUID = uid
	info.RealGID = gid
	info.EffectiveGID = gid
	info.Username = u.Username

	g, err := user.LookupGroupId(u.Gid)
	if err != nil {
		info.PrimaryGroup = u.Gid
	} else {
		info.PrimaryGroup = g.Name
	}

	groups, err := u.GroupIds()
	if err != nil {
		return nil, fmt.Errorf("could not get supplemental groups for user %s: %w", username, err)
	}
	info.SupplementalGIDs = mergeGroups(strconv.Itoa(info.EffectiveGID), groups)
	return info, nil
}

// mergeGroups puts primary first and removes duplicates, matching the group
// list printed by GNU id.
func mergeGroups(primary string, groups []string) []string {
	merged := make([]string, 0, len(groups)+1)
	merged = append(merged, primary)
	seen := map[string]bool{primary: true}
	for _, gid := range groups {
		if seen[gid] {
			continue
		}
		seen[gid] = true
		merged = append(merged, gid)
	}
	return merged
}

func userID(info *Info, opt options) string {
	if opt.printName {
		return info.Username
	}
	if opt.printReal {
		return strconv.Itoa(info.RealUID)
	}
	return strconv.Itoa(info.EffectiveUID)
}

func groupID(info *Info, opt options) string {
	id := info.EffectiveGID
	if opt.printReal {
		id = info.RealGID
	}
	if opt.printName {
		if g, err := user.LookupGroupId(strconv.Itoa(id)); err == nil {
			return g.Name
		}
	}
	return strconv.Itoa(id)
}

func allGroupIDs(info *Info, names bool, delimiter string) string {
	ids := make([]string, 0, len(info.SupplementalGIDs))
	for _, gid := range info.SupplementalGIDs {
		if names {
			if g, err := user.LookupGroupId(gid); err == nil {
				ids = append(ids, g.Name)
				continue
			}
		}
		ids = append(ids, gid)
	}
	return strings.Join(ids, delimiter)
}

func defaultFormat(info *Info) string {
	uid := fmt.Sprintf("%d(%s)", info.RealUID, info.Username)
	gid := fmt.Sprintf("%d(%s)", info.RealGID, info.PrimaryGroup)

	groups := make([]string, 0, len(info.SupplementalGIDs))
	for _, gidStr := range info.SupplementalGIDs {
		gid, _ := strconv.Atoi(gidStr)
		name := gidStr
		if g, err := user.LookupGroupId(gidStr); err == nil {
			name = g.Name
		}
		groups = append(groups, fmt.Sprintf("%d(%s)", gid, name))
	}

	return fmt.Sprintf("uid=%s gid=%s groups=%s", uid, gid, strings.Join(groups, ","))
}

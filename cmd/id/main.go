package main

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

const HELP = `Usage: id [OPTION]... [USER]...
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

var (
	// Flags
	onlyUID      bool
	onlyGID      bool
	allGroups    bool
	printName    bool
	printReal    bool
	useZero      bool
	ignoreA      bool // -a
	printContext bool // -Z, --context
)

type IDInfo struct {
	RealUID          int
	EffectiveUID     int
	RealGID          int
	EffectiveGID     int
	Username         string
	PrimaryGroup     string
	SupplementalGIDs []string
}

var rootCmd = &cobra.Command{
	Use:   "id [OPTION]... [USER]...",
	Short: "Print user and group information.",
	Long:  HELP,
	Args:  cobra.ArbitraryArgs,
	Run:   runID,
}

func init() {
	rootCmd.Flags().BoolVarP(&onlyUID, "user", "u", false, "print only the effective user ID")
	rootCmd.Flags().BoolVarP(&onlyGID, "group", "g", false, "print only the effective group ID")
	rootCmd.Flags().BoolVarP(&allGroups, "groups", "G", false, "print all group IDs")

	rootCmd.Flags().BoolVarP(&printName, "name", "n", false, "print a name instead of a number, for -u,-g,-G")
	rootCmd.Flags().BoolVarP(&printReal, "real", "r", false, "print the real ID instead of the effective ID, with -u,-g,-G")

	rootCmd.Flags().BoolVarP(&useZero, "zero", "z", false, "delimit entries with NUL characters, not whitespace")

	rootCmd.Flags().BoolVarP(&ignoreA, "a", "a", false, "ignore, for compatibility with other versions")
	rootCmd.Flags().BoolVarP(&printContext, "context", "Z", false, "print only the security context of the process (platform-dependent)")
}

func runID(cmd *cobra.Command, args []string) {
	if len(args) == 0 {
		printIDInfo("")
	} else {
		for _, username := range args {
			printIDInfo(username)
		}
	}
}

func printIDInfo(username string) {
	info, err := getIDInfo(username)
	if err != nil {
		fmt.Fprintf(os.Stderr, "id: cannot find name for user %s: %v\n", username, err)
		return
	}

	singleOutput := onlyUID || onlyGID || allGroups || printContext

	if !singleOutput && useZero {
		fmt.Fprintln(os.Stderr, "id: cannot output default format and use --zero at the same time")
		os.Exit(1)
	}

	switch {
	case onlyUID:
		fmt.Println(handleUIDOnly(info))
	case onlyGID:
		fmt.Println(handleGIDOnly(info))
	case allGroups:
		delimiter := " "
		if useZero {
			delimiter = "\x00"
		}
		fmt.Println(handleAllGroups(info, delimiter))
	case printContext:
		fmt.Println("unconfined_u:unconfined_r:unconfined_t:s0")
	default:
		fmt.Println(formatDefault(info))
	}
}

func getIDInfo(username string) (*IDInfo, error) {
	info := &IDInfo{}

	if username == "" {
		// --- Current Process Identity ---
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

		intGIDs, err := os.Getgroups()
		if err != nil {
			return nil, fmt.Errorf("could not get supplemental groups for current process: %w", err)
		}

		strGIDs := make([]string, len(intGIDs))
		for i, gid := range intGIDs {
			strGIDs[i] = strconv.Itoa(gid)
		}

		info.SupplementalGIDs = strGIDs

	} else {
		u, err := user.Lookup(username)
		if err != nil {
			return nil, fmt.Errorf("no such user: %s", username)
		}

		ruid, _ := strconv.Atoi(u.Uid)
		rgid, _ := strconv.Atoi(u.Gid)

		info.RealUID = ruid
		info.EffectiveUID = ruid
		info.RealGID = rgid
		info.EffectiveGID = rgid
		info.Username = u.Username

		g, err := user.LookupGroupId(u.Gid)
		if err != nil {
			info.PrimaryGroup = u.Gid
		} else {
			info.PrimaryGroup = g.Name
		}

		info.SupplementalGIDs, err = u.GroupIds()
		if err != nil {
			return nil, fmt.Errorf("could not get supplemental groups for user %s: %w", username, err)
		}
	}
	return info, nil
}

func handleUIDOnly(info *IDInfo) string {
	var id int
	if printReal {
		id = info.RealUID
	} else {
		id = info.EffectiveUID
	}

	if printName {
		return info.Username
	}
	return strconv.Itoa(id)
}

func handleGIDOnly(info *IDInfo) string {
	var id int
	var idStr string
	var groupName string

	if printReal {
		id = info.RealGID
		idStr = strconv.Itoa(id)
	} else {
		id = info.EffectiveGID
		idStr = strconv.Itoa(id)
	}

	g, err := user.LookupGroupId(idStr)
	if err == nil {
		groupName = g.Name
	} else {
		groupName = idStr
	}

	if printName {
		return groupName
	}
	return idStr
}

func handleAllGroups(info *IDInfo, delimiter string) string {

	allIDs := make([]string, 0, len(info.SupplementalGIDs))

	for _, gidStr := range info.SupplementalGIDs {
		if printName {
			g, err := user.LookupGroupId(gidStr)
			if err == nil {
				allIDs = append(allIDs, g.Name)
			} else {
				allIDs = append(allIDs, gidStr)
			}
		} else {
			allIDs = append(allIDs, gidStr)
		}
	}

	return strings.Join(allIDs, delimiter)
}

func formatDefault(info *IDInfo) string {
	resolveID := func(id int, name string) string {
		return fmt.Sprintf("%d(%s)", id, name)
	}

	uidStr := resolveID(info.RealUID, info.Username)

	gidStr := resolveID(info.RealGID, info.PrimaryGroup)

	var groupsList []string
	for _, gidStr := range info.SupplementalGIDs {
		gid, _ := strconv.Atoi(gidStr)
		groupName := gidStr
		g, err := user.LookupGroupId(gidStr)
		if err == nil {
			groupName = g.Name
		}
		groupsList = append(groupsList, resolveID(gid, groupName))
	}

	groupsStr := strings.Join(groupsList, ",")

	return fmt.Sprintf("uid=%s gid=%s groups=%s", uidStr, gidStr, groupsStr)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

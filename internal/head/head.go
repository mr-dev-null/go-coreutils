package head

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/mohammad-kh1/go-coreutils/internal/errors"
	"github.com/mohammad-kh1/go-coreutils/internal/fileutil"
	"github.com/mohammad-kh1/go-coreutils/internal/version"
	"github.com/spf13/cobra"
)

const help = `Usage: head [OPTION]... [FILE]...
Print the first 10 lines of each FILE to standard output.
With more than one FILE, precede each with a header giving the file name.

With no FILE, or when FILE is -, read standard input.

Mandatory arguments to long options are mandatory for short options too.
 -c, --bytes=[-]NUM          print the first NUM bytes of each file;
                             with the leading '-', print all but the last
                             NUM bytes of each file
 -n, --lines=[-]NUM          print the first NUM lines instead of the first 10;
                             with the leading '-', print all but the last
                             NUM lines of each file
 -q, --quiet, --silent       never print headers giving file names
 -v, --verbose               always print headers giving file names
 -z, --zero-terminated       line delimiter is NUL, not newline
     --help                  display this help and exit
     --version               output version information and exit
`

// options controls how much of each input head prints.
type options struct {
	lines          int
	bytes          int
	zeroTerminated bool
	verbose        bool
	quiet          bool
}

// NewCommand builds the cobra command for head.
func NewCommand() *cobra.Command {
	var (
		opt         options
		showVersion bool
	)

	cmd := &cobra.Command{
		Use:   "head [OPTION]... [FILE]...",
		Short: "Print the first 10 lines of each FILE to standard output.",
		Long:  help,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Println(version.Version)
				return
			}

			out := bufio.NewWriter(os.Stdout)
			defer out.Flush()

			if len(args) == 0 {
				pipe(out, os.Stdin, "standard input", false, opt)
				return
			}

			multiple := len(args) > 1
			for i, name := range args {
				// GNU head separates the output of multiple files with a
				// blank line before each header.
				if i > 0 && showHeader(multiple, opt) {
					out.WriteByte('\n')
				}
				if name == "-" {
					pipe(out, os.Stdin, "standard input", multiple, opt)
					continue
				}
				headFile(out, name, multiple, opt)
			}
		},
	}

	flags := cmd.Flags()
	flags.IntVarP(&opt.lines, "lines", "n", 10, "print the first NUM lines instead of the first 10")
	flags.IntVarP(&opt.bytes, "bytes", "c", 0, "print the first NUM bytes of each file")
	flags.BoolVarP(&opt.verbose, "verbose", "v", false, "always print headers giving file names")
	flags.BoolVarP(&opt.quiet, "quiet", "q", false, "never print headers giving file names")
	flags.BoolVarP(&opt.zeroTerminated, "zero-terminated", "z", false, "line delimiter is NUL, not newline")
	flags.BoolVarP(&showVersion, "version", "V", false, "output version information and exit")
	return cmd
}

// headFile validates name and streams its head to w.
func headFile(w io.Writer, name string, multiple bool, opt options) {
	info, err := os.Stat(name)
	if err != nil {
		errors.FileError("head", name, err)
		return
	}
	if info.IsDir() {
		errors.DirectoryError("head", name)
		return
	}

	file, err := os.Open(name)
	if err != nil {
		errors.FileError("head", name, err)
		return
	}
	defer file.Close()

	pipe(w, file, name, multiple, opt)
}

// showHeader reports whether file-name headers should be printed.
func showHeader(multiple bool, opt options) bool {
	return opt.verbose || (multiple && !opt.quiet)
}

// pipe writes the header (when needed) followed by the requested part of r.
func pipe(w io.Writer, r io.Reader, label string, multiple bool, opt options) {
	if showHeader(multiple, opt) {
		fmt.Fprintf(w, "==> %s <==\n", label)
	}

	if opt.bytes > 0 {
		io.Copy(w, io.LimitReader(r, int64(opt.bytes)))
		return
	}
	writeLines(w, r, opt.lines, opt.zeroTerminated)
}

// writeLines copies at most maxLines terminated lines from r to w.
func writeLines(w io.Writer, r io.Reader, maxLines int, zeroTerminated bool) {
	if maxLines <= 0 {
		return
	}

	delim := byte('\n')
	if zeroTerminated {
		delim = 0
	}

	reader := bufio.NewReaderSize(r, fileutil.BufferSize("-"))
	for count := 0; count < maxLines; count++ {
		line, err := reader.ReadString(delim)
		if len(line) > 0 {
			if _, werr := io.WriteString(w, line); werr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

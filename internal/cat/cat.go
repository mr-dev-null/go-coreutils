package cat

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mohammad-kh1/go-coreutils/internal/fileutil"
	"github.com/mohammad-kh1/go-coreutils/internal/version"
	"github.com/spf13/cobra"
)

const help = `With no FILE, or when FILE is -, read standard input.

 -A, --show-all           equivalent to -vET
 -b, --number-nonblank    number nonempty output lines, overrides -n
 -e                       equivalent to -vE
 -E, --show-ends          display $ at end of each line
 -n, --number             number all output lines
 -s, --squeeze-blank      suppress repeated empty output lines
 -t                       equivalent to -vT
 -T, --show-tabs          display TAB characters as ^I
 -u                       (ignored)
 -v, --show-nonprinting   use ^ and M- notation, except for LFD and TAB
     --help        display this help and exit
     --version     output version information and exit

Examples:
   cat f - g  Output f's contents, then standard input, then g's contents.
   cat        Copy standard input to standard output.

GNU coreutils online help: <https://www.gnu.org/software/coreutils/>
Full documentation <https://www.gnu.org/software/coreutils/cat>
or available locally via: info '(coreutils) cat invocation'`

// options controls how bytes written by Write are decorated.
type options struct {
	numberLines    bool
	numberNonBlank bool
	showEnds       bool
	squeezeBlank   bool
	showTabs       bool
	showNonPrint   bool
}

// NewCommand builds the cobra command for cat.
func NewCommand() *cobra.Command {
	var (
		opt         options
		showAll     bool
		showEnds    bool
		showTabs    bool
		showVersion bool
		ignoredU    bool
	)

	cmd := &cobra.Command{
		Use:   "cat [OPTION]... [FILE]...",
		Short: "Concatenate FILE(s) to standard output.",
		Long:  help,
		Args:  cobra.ArbitraryArgs,
		Run: func(cmd *cobra.Command, args []string) {
			if showVersion {
				fmt.Println(version.Version)
				return
			}
			if showAll {
				opt.showNonPrint, opt.showEnds, opt.showTabs = true, true, true
			}
			if showEnds {
				opt.showNonPrint, opt.showEnds = true, true
			}
			if showTabs {
				opt.showNonPrint, opt.showTabs = true, true
			}

			out := bufio.NewWriterSize(os.Stdout, 1<<20)
			defer out.Flush()

			// Line numbers continue across files, as in GNU cat.
			p := &printer{opt: opt}
			ok := fileutil.Each("cat", args, func(r io.Reader) {
				if err := p.write(out, r); err != nil {
					fmt.Fprintf(os.Stderr, "cat: read error: %v\n", err)
				}
			})
			if !ok {
				out.Flush()
				os.Exit(1)
			}
		},
	}

	flags := cmd.Flags()
	flags.BoolVarP(&opt.numberLines, "number", "n", false, "number all output lines")
	flags.BoolVarP(&opt.numberNonBlank, "number-nonblank", "b", false, "number nonempty output lines, overrides -n")
	flags.BoolVarP(&opt.showEnds, "show-ends", "E", false, "display $ at end of each line")
	flags.BoolVarP(&opt.squeezeBlank, "squeeze-blank", "s", false, "suppress repeated empty output lines")
	flags.BoolVarP(&opt.showTabs, "show-tabs", "T", false, "display TAB characters as ^I")
	flags.BoolVarP(&opt.showNonPrint, "show-nonprinting", "v", false, "use ^ and M- notation, except for LFD and TAB")
	flags.BoolVarP(&showAll, "show-all", "A", false, "equivalent to -vET")
	flags.BoolVarP(&showEnds, "e", "e", false, "equivalent to -vE")
	flags.BoolVarP(&showTabs, "t", "t", false, "equivalent to -vT")
	flags.BoolVarP(&ignoredU, "u", "u", false, "(ignored)")
	flags.BoolVar(&showVersion, "version", false, "output version information and exit")
	return cmd
}

// printer copies inputs to an output while keeping numbering state, which
// continues across the files named on the command line.
type printer struct {
	opt    options
	lineNo int
}

// Write copies one input to w.
func Write(w io.Writer, r io.Reader, opt options) error {
	return (&printer{opt: opt}).write(w, r)
}

func (p *printer) write(w io.Writer, r io.Reader) error {
	reader := bufio.NewReader(r)
	out := bufio.NewWriterSize(w, 1<<20)
	defer out.Flush()

	previousBlank := false

	for {
		line, err := reader.ReadString('\n')

		if len(line) == 0 {
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return err
			}
		}

		hasNewline := line[len(line)-1] == '\n'
		text := line
		if hasNewline {
			text = line[:len(line)-1]
		}

		blank := text == ""
		if p.opt.squeezeBlank && blank && previousBlank {
			if err == io.EOF {
				return nil
			}
			continue
		}
		previousBlank = blank

		if p.opt.showNonPrint {
			text = visible(text)
		}
		if p.opt.showTabs {
			text = strings.ReplaceAll(text, "\t", "^I")
		}
		if p.opt.showEnds && hasNewline {
			text += "$"
		}

		numbered := p.opt.numberLines
		if p.opt.numberNonBlank {
			// -b overrides -n and leaves blank lines unnumbered.
			numbered = !blank
		}
		if numbered {
			p.lineNo++
			fmt.Fprintf(out, "%6d\t", p.lineNo)
		}
		out.WriteString(text)
		if hasNewline {
			out.WriteByte('\n')
		}

		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

// visible renders bytes outside the printable range using cat's ^ and M-
// notation. Tabs and newlines are left for the -T option to handle.
func visible(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c < 9 || (c > 10 && c < 32):
			out = append(out, '^', c+64)
		case c == 127:
			out = append(out, '^', '?')
		case c == 255:
			out = append(out, 'M', '-', '^', '?')
		case c >= 160:
			out = append(out, 'M', '-', c-128)
		case c >= 128:
			out = append(out, 'M', '-', '^', c-128+64)
		default:
			out = append(out, c)
		}
	}
	return string(out)
}

package errors

import (
	"fmt"
	"os"
)

const cutFieldMessage = `you must specify a list of bytes, characters, or fields
Try 'cut --help' for more information.`

// FileError prints a GNU-style diagnostic for an error returned by os.Stat or
// os.Open.
func FileError(command, name string, err error) {
	switch {
	case os.IsNotExist(err):
		fmt.Fprintf(os.Stderr, "%s: %s: No such file or directory\n", command, name)
	case os.IsPermission(err):
		fmt.Fprintf(os.Stderr, "%s: %s: Permission denied\n", command, name)
	default:
		fmt.Fprintf(os.Stderr, "%s: %s: %v\n", command, name, err)
	}
}

// DirectoryError prints the diagnostic used when a FILE operand is a directory.
func DirectoryError(command, name string) {
	fmt.Fprintf(os.Stderr, "%s: %s: Is a directory\n", command, name)
}

// CutFieldError prints cut's missing-list diagnostic.
func CutFieldError(command string) {
	fmt.Fprintf(os.Stderr, "%s: %s\n", command, cutFieldMessage)
}

// CutDelimiterError prints cut's diagnostic for a multi-character delimiter.
func CutDelimiterError(command string) {
	fmt.Fprintf(os.Stderr, "%s: the delimiter must be a single character\nTry '%s --help' for more information.\n", command, command)
}

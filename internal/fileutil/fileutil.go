package fileutil

import (
	"io"
	"os"
	"runtime"

	"github.com/mohammad-kh1/go-coreutils/internal/errors"
)

const (
	kb = 1024
	mb = 1024 * kb
)

// BufferSize chooses a buffered reader size based on the size of path, the
// amount of physical memory, and the target architecture.
func BufferSize(path string) int {
	size := 4 * kb

	if info, err := os.Stat(path); err == nil && info.Size() > 100*mb {
		size = 32 * kb
	}

	if mem := totalMemory(); mem > 0 && mem < 256*mb {
		size = 2 * kb
	}

	switch runtime.GOARCH {
	case "arm", "arm64":
		size = 2 * kb
	}

	return size
}

// Each calls fn for every input named in paths, in order. With no paths, or
// for a path of "-", it reads standard input. Files are closed before the next
// one is opened, and unreadable files or directories are reported on stderr
// without stopping the remaining inputs. It returns true only when every input
// was read successfully.
func Each(command string, paths []string, fn func(io.Reader)) bool {
	if len(paths) == 0 {
		fn(os.Stdin)
		return true
	}

	ok := true
	for _, path := range paths {
		if path == "-" {
			fn(os.Stdin)
			continue
		}
		if !eachFile(command, path, fn) {
			ok = false
		}
	}
	return ok
}

func eachFile(command, path string, fn func(io.Reader)) bool {
	info, err := os.Stat(path)
	if err != nil {
		errors.FileError(command, path, err)
		return false
	}
	if info.IsDir() {
		errors.DirectoryError(command, path)
		return false
	}

	file, err := os.Open(path)
	if err != nil {
		errors.FileError(command, path, err)
		return false
	}
	defer file.Close()

	fn(file)
	return true
}

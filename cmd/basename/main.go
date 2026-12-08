package main

import (
	"github.com/mohammad-kh1/go-coreutils/internal/basename"
	"github.com/mohammad-kh1/go-coreutils/internal/cli"
)

func main() {
	cli.Execute(basename.NewCommand())
}

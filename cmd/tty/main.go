package main

import (
	"github.com/mohammad-kh1/go-coreutils/internal/cli"
	"github.com/mohammad-kh1/go-coreutils/internal/tty"
)

func main() {
	cli.Execute(tty.NewCommand())
}

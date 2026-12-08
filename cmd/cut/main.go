package main

import (
	"github.com/mohammad-kh1/go-coreutils/internal/cli"
	"github.com/mohammad-kh1/go-coreutils/internal/cut"
)

func main() {
	cli.Execute(cut.NewCommand())
}

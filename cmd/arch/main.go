package main

import (
	"github.com/mohammad-kh1/go-coreutils/internal/arch"
	"github.com/mohammad-kh1/go-coreutils/internal/cli"
)

func main() {
	cli.Execute(arch.NewCommand())
}

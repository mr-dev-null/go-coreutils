package main

import (
	"github.com/mohammad-kh1/go-coreutils/internal/cli"
	"github.com/mohammad-kh1/go-coreutils/internal/yes"
)

func main() {
	cli.Execute(yes.NewCommand())
}

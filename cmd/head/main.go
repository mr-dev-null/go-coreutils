package main

import (
	"github.com/mohammad-kh1/go-coreutils/internal/cli"
	"github.com/mohammad-kh1/go-coreutils/internal/head"
)

func main() {
	cli.Execute(head.NewCommand())
}

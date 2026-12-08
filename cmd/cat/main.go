package main

import (
	"github.com/mohammad-kh1/go-coreutils/internal/cat"
	"github.com/mohammad-kh1/go-coreutils/internal/cli"
)

func main() {
	cli.Execute(cat.NewCommand())
}

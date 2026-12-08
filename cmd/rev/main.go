package main

import (
	"github.com/mohammad-kh1/go-coreutils/internal/cli"
	"github.com/mohammad-kh1/go-coreutils/internal/rev"
)

func main() {
	cli.Execute(rev.NewCommand())
}

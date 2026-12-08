package main

import (
	"github.com/mohammad-kh1/go-coreutils/internal/cli"
	"github.com/mohammad-kh1/go-coreutils/internal/sleep"
)

func main() {
	cli.Execute(sleep.NewCommand())
}

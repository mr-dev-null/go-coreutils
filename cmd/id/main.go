package main

import (
	"github.com/mohammad-kh1/go-coreutils/internal/cli"
	"github.com/mohammad-kh1/go-coreutils/internal/id"
)

func main() {
	cli.Execute(id.NewCommand())
}

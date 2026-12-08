package main

import (
	"github.com/mohammad-kh1/go-coreutils/internal/cli"
	"github.com/mohammad-kh1/go-coreutils/internal/hostid"
)

func main() {
	cli.Execute(hostid.NewCommand())
}

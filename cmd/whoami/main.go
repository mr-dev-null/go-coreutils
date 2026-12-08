package main

import (
	"github.com/mohammad-kh1/go-coreutils/internal/cli"
	"github.com/mohammad-kh1/go-coreutils/internal/whoami"
)

func main() {
	cli.Execute(whoami.NewCommand())
}

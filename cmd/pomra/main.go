package main

import (
	"os"

	"github.com/BTF-Kabir-2020/pomra/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:]))
}

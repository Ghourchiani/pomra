package main

import (
	"fmt"
	"os"

	"github.com/BTF-Kabir-2020/pomra/internal/cli"
)

func main() {
	code := 1
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "pomra: process panic recovered: %v\n", r)
			os.Exit(1)
		}
		os.Exit(code)
	}()
	code = cli.Main(os.Args[1:])
}

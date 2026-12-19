package main

import (
	"example.com/go-food-ordering-demo/internal/cli"
	"os"
)

func main() { cli.Main(os.Args[1:]) }

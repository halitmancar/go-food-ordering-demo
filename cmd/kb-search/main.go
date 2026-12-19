package main

import (
	"example.com/go-food-ordering-demo/internal/cli"
	"os"
	"strings"
)

func main() { cli.Main([]string{"-ask", "help " + strings.Join(os.Args[1:], " ")}) }

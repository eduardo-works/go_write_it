package main

import (
	"os"

	"github.com/eduardo-works/go_writeit/pkg/sqldb"
)

func main() {
	os.Exit(run())
}

func run() int {
	defer sqldb.Close()

	return 0
}

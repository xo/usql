// Command usql is the universal command-line interface for SQL databases.
//
//go:debug x509negativeserial=1
package main

//go:generate go run gen.go

import (
	"context"
	"os"

	"github.com/xo/usql/cli"
)

func main() {
	if code := cli.Main(context.Background(), cli.Config{}); code != 0 {
		os.Exit(code)
	}
}

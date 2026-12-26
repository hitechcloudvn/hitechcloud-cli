// Command hitechcloud is the HiTechCloud command-line client.
package main

import (
	"os"

	"github.com/hitechcloudvn/hitechcloud-cli/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// Command tfdoc generates and verifies design documents from Terraform.
package main

import (
	"os"

	"github.com/lvcas0x1/tfdoc/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}

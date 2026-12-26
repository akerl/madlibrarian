// madlibrarian generates quotes from custom input and templates
package main

import (
	"fmt"
	"os"

	"github.com/akerl/madlibrarian/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

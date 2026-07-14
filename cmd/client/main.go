// Command client — кроссплатформенный CLI-клиент.
package main

import (
	"fmt"
	"os"

	"github.com/vrnvgasu/gophKeeper/internal/client/commands"
)

var (
	buildVersion = "N/A"
	buildDate    = "N/A"
)

func main() {
	commands.SetBuildInfo(buildVersion, buildDate)

	if err := commands.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

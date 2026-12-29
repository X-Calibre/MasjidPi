// Export the built-in station catalogue as an unsigned revision-one template.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/X-Calibre/MasjidFrame/backend/internal/radio"
)

func main() {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(radio.Document{SchemaVersion: 1, Revision: 1, Stations: radio.Catalogue()}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

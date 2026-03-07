package heliumsync

import "embed"

// SetupScript contains the embedded setup script.
//
//go:embed scripts/install.sh
var SetupScript embed.FS

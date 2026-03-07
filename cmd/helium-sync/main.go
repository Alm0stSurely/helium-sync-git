package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// version is set at build time via -ldflags "-X main.version=<ver>".
// Falls back to "dev" for local builds.
var version = "dev"

func main() {
	rootCmd := &cobra.Command{
		Use:   "helium-sync",
		Short: "Synchronize Helium browser profile data via Git",
		Long: `helium-sync synchronizes selected Helium browser profile data
across devices using a private Git repository. It supports automatic background sync
via systemd timer, a system tray icon, and a browser extension.`,
		Version: version,
	}

	var enableSync bool
	var disableSync bool
	rootCmd.PersistentFlags().BoolVar(&enableSync, "enable", false, "Enable automatic syncing")
	rootCmd.PersistentFlags().BoolVar(&disableSync, "disable", false, "Disable automatic syncing")

	rootCmd.RunE = func(cmd *cobra.Command, args []string) error {
		if enableSync {
			return runEnable()
		}
		if disableSync {
			return runDisable()
		}
		return cmd.Help()
	}

	rootCmd.AddCommand(
		newSyncCmd(),
		newRestoreCmd(),
		newConfigCmd(),
		newLogsCmd(),
		newStatusCmd(),
		newSetupCmd(),
		&cobra.Command{
			Use:   "native-host",
			Short: "Run the browser native messaging host",
			Run: func(cmd *cobra.Command, args []string) {
				RunNativeHost()
			},
		},
		&cobra.Command{
			Use:   "tray",
			Short: "Run the system tray icon",
			Run: func(cmd *cobra.Command, args []string) {
				RunTray()
			},
		},
	)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func exitError(msg string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s: %v\n", msg, err)
	} else {
		fmt.Fprintf(os.Stderr, "Error: %s\n", msg)
	}
	os.Exit(1)
}

package main

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	"github.com/getlantern/systray"
	"github.com/stonespren/helium-sync/internal/config"
	"github.com/stonespren/helium-sync/internal/sync"
)

func RunTray() {
	systray.Run(onReady, onExit)
}

func onReady() {
	systray.SetTitle("Helium Sync")
	systray.SetTooltip("Helium Sync - Idle")
	systray.SetIcon(IconIdle)

	mSync := systray.AddMenuItem("Sync Now", "Trigger a manual synchronization")
	systray.AddSeparator()
	mLogs := systray.AddMenuItem("View Logs", "Open the log file")
	mConfig := systray.AddMenuItem("Open Config Folder", "Open the configuration directory")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Stop Helium Sync tray")

	// Create a log bridge to update tray icon status
	bridge := &trayLogBridge{}
	sync.AddLogListener(bridge)

	for {
		select {
		case <-mSync.ClickedCh:
			mSync.Disable()
			go func() {
				defer mSync.Enable()
				performTraySync()
			}()
		case <-mLogs.ClickedCh:
			openFile(sync.LogFilePath())
		case <-mConfig.ClickedCh:
			openFile(config.ConfigFilePath())
		case <-mQuit.ClickedCh:
			systray.Quit()
			return
		}
	}
}

func onExit() {
	// Clean up here
}

type trayLogBridge struct{}

func (t *trayLogBridge) OnLog(entry sync.LogEntry) {
	if entry.Level == "error" {
		systray.SetTooltip("Helium Sync - Error: " + entry.Message)
		systray.SetIcon(IconError)
	} else {
		systray.SetTooltip("Helium Sync - " + entry.Message)
	}
}

func performTraySync() {
	systray.SetTooltip("Helium Sync - Syncing...")
	systray.SetIcon(IconSyncing)
	
	cfg, err := config.Load()
	if err != nil {
		systray.SetTooltip("Helium Sync - Config Error")
		systray.SetIcon(IconError)
		return
	}

	engine, err := sync.NewEngine(cfg)
	if err != nil {
		systray.SetTooltip("Helium Sync - Init Error")
		systray.SetIcon(IconError)
		return
	}

	// Set KDE-specific conflict resolver
	engine.SetConflictResolver(func(profileName string, conflicts []sync.Delta) (sync.ConflictChoice, error) {
		msg := fmt.Sprintf("Conflict detected in profile '%s'. Both your computer and the Git repo have new changes.\n\nFiles:\n", profileName)
		for _, c := range conflicts {
			msg += "- " + c.RelPath + "\n"
		}
		msg += "\nWhat would you like to do?"

		cmd := exec.Command("kdialog", "--title", "Helium Sync Conflict",
			"--menu", msg,
			"local", "Keep my local files (Upload)",
			"remote", "Keep the Git repo files (Download)")
		
		output, err := cmd.Output()
		if err != nil {
			return sync.ChoiceKeepLocal, fmt.Errorf("kdialog failed: %w", err)
		}

		choice := string(output)
		if choice == "remote" {
			return sync.ChoiceKeepRemote, nil
		}
		return sync.ChoiceKeepLocal, nil
	})

	// Always use force=true when manually triggered from the tray icon,
	// as the active profile may be locked by the browser.
	_, err = engine.SyncAllProfiles(context.Background(), false, true)
	if err != nil {
		systray.SetTooltip("Helium Sync - Sync Failed")
		systray.SetIcon(IconError)
		exec.Command("notify-send", "Helium Sync", "Synchronization failed. See logs for details.", "-i", "dialog-error").Run()
	} else {
		systray.SetTooltip("Helium Sync - Success")
		systray.SetIcon(IconSuccess)
		exec.Command("notify-send", "Helium Sync", "Synchronization successful!", "-i", "dialog-information").Run()
		
		// Reset to idle after 5 seconds
		go func() {
			time.Sleep(5 * time.Second)
			systray.SetIcon(IconIdle)
			systray.SetTooltip("Helium Sync - Idle")
		}()
	}
}

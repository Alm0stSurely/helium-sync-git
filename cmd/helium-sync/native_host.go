package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/stonespren/helium-sync/internal/config"
	"github.com/stonespren/helium-sync/internal/sync"
)

// NativeRequest represents a message from the browser extension.
type NativeRequest struct {
	Command string `json:"command"`
}

// NativeResponse represents a message to the browser extension.
type NativeResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Level   string `json:"level,omitempty"`
}

var (
	// We save the real stdout to use ONLY for the protocol
	protocolStdout *os.File
)

// logBridge implements sync.LogListener to pipe Go logs to the browser extension.
type logBridge struct{}

func (lb *logBridge) OnLog(entry sync.LogEntry) {
	msg := entry.Message
	if entry.Error != "" {
		msg = fmt.Sprintf("%s: %s", entry.Message, entry.Error)
	}
	sendResponse(NativeResponse{
		Status:  "PROGRESS",
		Message: msg,
		Level:   entry.Level,
	})
}

// RunNativeHost implements the Chromium native messaging protocol.
func RunNativeHost() {
	// IMPORTANT: Save the real stdout, then redirect os.Stdout to Stderr.
	// This prevents any fmt.Print or library logs from breaking the protocol.
	protocolStdout = os.NewFile(uintptr(os.Stdout.Fd()), "/dev/stdout")
	os.Stdout = os.Stderr

	// If SSH_AUTH_SOCK is missing (common when browser starts the process),
	// attempt to find common agent sockets like 1Password.
	if os.Getenv("SSH_AUTH_SOCK") == "" {
		home, _ := os.UserHomeDir()
		onePassSock := filepath.Join(home, ".1password", "agent.sock")
		if _, err := os.Stat(onePassSock); err == nil {
			os.Setenv("SSH_AUTH_SOCK", onePassSock)
		}
	}

	// Initialize logger (now logging safely to file/stderr)
	if err := sync.Init(true); err != nil {
		// We can't use sendResponse yet because we haven't finished setup
		fmt.Fprintf(os.Stderr, "Logger Init Failed: %v\n", err)
	}
	defer sync.Close()

	bridge := &logBridge{}
	sync.AddLogListener(bridge)
	defer sync.RemoveLogListener(bridge)

	for {
		var length uint32
		err := binary.Read(os.Stdin, binary.LittleEndian, &length)
		if err != nil {
			if err == io.EOF {
				return
			}
			return
		}

		msgBody := make([]byte, length)
		_, err = io.ReadFull(os.Stdin, msgBody)
		if err != nil {
			return
		}

		var req NativeRequest
		if err := json.Unmarshal(msgBody, &req); err != nil {
			continue
		}

		if req.Command == "sync" {
			handleSync()
		} else if req.Command == "edit-config" {
			openContainingFolder(config.ConfigFilePath())
			sendResponse(NativeResponse{Status: "SUCCESS", Message: "Config folder opened."})
		}
	}
}

func handleSync() {
	cfg, err := config.Load()
	if err != nil {
		sendResponse(NativeResponse{Status: "ERROR", Message: fmt.Sprintf("Config Load Failed: %v", err)})
		return
	}

	engine, err := sync.NewEngine(cfg)
	if err != nil {
		sendResponse(NativeResponse{Status: "ERROR", Message: fmt.Sprintf("Engine Init Failed: %v", err)})
		return
	}

	// Always use force=true when triggered from the browser extension, 
	// as the active profile will naturally be locked by Helium.
	_, err = engine.SyncAllProfiles(context.Background(), false, true)
	if err != nil {
		sendResponse(NativeResponse{Status: "ERROR", Message: err.Error()})
	} else {
		sendResponse(NativeResponse{Status: "SUCCESS", Message: "Sync completed successfully."})
	}
}

func sendResponse(resp NativeResponse) {
	data, _ := json.Marshal(resp)
	// Write to the SAVED protocolStdout, not the redirected os.Stdout
	binary.Write(protocolStdout, binary.LittleEndian, uint32(len(data)))
	protocolStdout.Write(data)
}

func openFile(path string) {
	openContainingFolder(path)
}

func openContainingFolder(path string) {
	dir := filepath.Dir(path)
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "windows":
		cmd = "explorer"
		args = []string{dir}
	case "darwin":
		cmd = "open"
		args = []string{dir}
	default: // linux and others
		cmd = "xdg-open"
		args = []string{dir}
	}
	exec.Command(cmd, args...).Start()
}

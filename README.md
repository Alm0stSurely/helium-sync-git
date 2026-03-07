# ☁️ Helium Sync Git

**Helium Sync** is a powerful, privacy-focused synchronization tool for the [Helium Browser](https://github.com/imputnet/helium). It allows you to securely sync your browser profile (Bookmarks, History, Extensions, and Preferences) across multiple devices using a private Git repository

> [!IMPORTANT]  
> This is a  fork of the original work by **[stonespren](https://github.com/stonespren)**. This version adds **End-to-End Encryption (E2EE)**, a **Git Backend**, a **System Tray UI**, and a **Browser Extension**. If you want to use S3, please use the original work.

---

## ✨ Features

- 🔐 **End-to-End Encryption (AES-256-GCM)**: Your data is encrypted locally with your private `sync_key` before being uploaded. No one (not even GitHub) can read your data.
- 📦 **Git Backend**: Use a private GitHub/GitLab repository for storage.
- 🔑 **SSH & 1Password Support**: Automatically uses your system's SSH keys and 1Password agent for passwordless, secure authentication.
- 🌐 **Browser Extension (WXT)**: Trigger syncs and view real-time progress directly from your browser toolbar.
- 🖥️ **System Tray**: A cross-platform tray icon for manual syncs and quick access to logs/config.
- 🔄 **Smart Three-Way Merge**: Intelligent conflict resolution for bookmarks and history.

---

## 🚀 One-Click Setup (Recommended)

The easiest way to get started on Linux is our interactive installer:

```bash
cd helium-sync
./scripts/install.sh
```

**The script will:**
1. Build the Go engine and Tray icon.
2. Build the WXT Browser Extension.
3. Guide you through Git and Encryption Key configuration.
4. Link the extension to your browser (Chrome/Brave/Helium).

---

## 🛠 Manual Installation

### 1. Prerequisites
- **Go** (1.21+)
- **Node.js & npm**
- A **Private Git Repository** (Use an SSH URL like `git@github.com:user/repo.git`).

### 2. Build and Run
```bash
# Build the engine
cd helium-sync
go build -o helium-sync ./cmd/helium-sync

# Sync your data (Use --force if your browser is currently open)
./helium-sync sync --force

# Securely migrate credentials to your system keyring
./helium-sync --migrate-config

# Start the Tray Icon
./helium-sync tray &
```

### 3. Register the Browser Extension
1. Go to `chrome://extensions` in your browser.
2. Enable **Developer Mode**.
3. Click **Load Unpacked** and select `helium-sync/extension/.output/chrome-mv3`.
4. Copy the **Extension ID** and run `./scripts/install.sh` to link it, or manually update your `NativeMessagingHosts` config.

---

## 🛡️ Security & Privacy

### Why use a `sync_key`?
Without a sync key, your data is stored in Git as plain text. By setting a `sync_key` in your `config.json`, Helium Sync will:
1. Derive a unique key using PBKDF2 (600,000 iterations).
2. Encrypt every file using AES-256-GCM.
3. Only upload the encrypted "blobs" to Git.

**Your `sync_key` never leaves your computer.**

### 🔑 System Keyring Integration
Helium Sync now automatically integrates with your system's secure keyring (GNOME Keyring, KWallet, macOS Keychain, or Windows Credential Manager).
- **Sensitive Credentials**: `GitToken` and `SyncKey` are no longer stored in plain text in `config.json`.
- **Automatic Migration**: The first time you sync, Helium Sync will move your credentials to the keyring and strip them from the local JSON file.
- **Manual Migration**: You can trigger this manually at any time:
  ```bash
  ./helium-sync --migrate-config
  ```

### What is NOT synced?
To keep you safe, Helium Sync **never** uploads:
- ❌ **Cookies**: Keeps you logged out on remote devices.
- ❌ **Passwords**: Uses the browser's native local encryption.
- ❌ **Active Sessions**: Prevents session hijacking.

---

## 📁 Project Structure

- `helium-sync/`: Core Go logic.
  - `internal/encryption/`: AES-GCM implementation.
  - `internal/git/`: Git transport layer.
  - `cmd/helium-sync/tray.go`: System tray UI.
- `extension/`: WXT-based browser extension.
- `scripts/`: Setup and autostart utilities.

---

## 🧪 Testing

Helium Sync includes a suite of unit tests to ensure your data remains secure and the synchronization logic is sound.

### Running Tests
To run all tests in the project:
```bash
cd helium-sync
go test ./...
```

### What is covered?
- **Encryption**: Verifies that AES-256-GCM correctly encrypts/decrypts and handles key derivation.
- **Config**: Ensures settings are parsed correctly and defaults are applied.
- **Sync Logic**: Validates the three-way comparison engine used to detect conflicts.

---

## 🙏 Credits & License
- Original Logic: **[stonespren/helium-sync](https://github.com/stonespren/helium-sync)**
- License: MIT

---
*Maintained with ❤️ for the Helium community.*

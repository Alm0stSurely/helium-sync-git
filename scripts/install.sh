#!/bin/bash

set -e

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Determine the project root (one level up from this script's directory)
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

echo -e "${BLUE}=======================================${NC}"
echo -e "${BLUE}      Helium Sync One-Click Setup      ${NC}"
echo -e "${BLUE}=======================================${NC}"

# 1. Build Go binary
echo -e "\n${GREEN}[1/4] Building Go Engine...${NC}"
cd "$PROJECT_ROOT"
go get github.com/go-git/go-git/v5/plumbing/transport/ssh
go mod tidy
go build -o helium-sync ./cmd/helium-sync
BIN_PATH="$(pwd)/helium-sync"

# 2. Build Extension
echo -e "\n${GREEN}[2/4] Building Browser Extension...${NC}"
cd "$PROJECT_ROOT/extension"
npm install
npm run build
EXT_PATH="$(pwd)/.output/chrome-mv3"

# 3. Configure
echo -e "\n${GREEN}[3/4] Configuration${NC}"
mkdir -p ~/.config/helium-sync
CONFIG_FILE="$HOME/.config/helium-sync/config.json"

echo "We recommend using an SSH Git URL (e.g., git@github.com:username/repo.git)"
echo "If you use an SSH URL, Helium Sync will automatically use your existing SSH keys."
read -p "Enter your private Git Repository URL: " GIT_URL

read -p "Enter a private Sync Key (for end-to-end encryption): " SYNC_KEY

read -p "Enter your Helium profile path (Press Enter for default: ~/.config/net.imput.helium): " HELIUM_DIR
HELIUM_DIR=${HELIUM_DIR:-"$HOME/.config/net.imput.helium"}

cat <<EOF > "$CONFIG_FILE"
{
  "sync_backend": "git",
  "git_url": "$GIT_URL",
  "sync_key": "$SYNC_KEY",
  "git_branch": "main",
  "helium_dir": "$HELIUM_DIR",
  "sync_interval_minutes": 15
}
EOF
echo "Configuration saved to $CONFIG_FILE"

# 4. Browser Setup
echo -e "\n${GREEN}[4/4] Browser Integration${NC}"
echo "To finish the setup, you need to load the extension into your browser."
echo "Please follow these steps carefully:"
echo "  1. Open your browser (Chrome/Brave/Helium)."
echo "  2. Navigate to chrome://extensions"
echo "  3. Turn on 'Developer mode' (usually a toggle in the top right)."
echo "  4. Click 'Load unpacked'."
echo "  5. Select this folder: $EXT_PATH"
echo "  6. Find 'Helium Sync' in your extensions list and copy its 'ID' (a long string of lowercase letters)."
echo ""
read -p "Paste your Extension ID here: " EXT_ID

if [ -z "$EXT_ID" ]; then
    echo "Extension ID is required. Exiting."
    exit 1
fi

# Write Native Messaging Host JSON to Chrome, Brave, and Helium paths
HOST_DIRS=(
  "$HOME/.config/google-chrome/NativeMessagingHosts"
  "$HOME/.config/BraveSoftware/Brave-Browser/NativeMessagingHosts"
  "$HOME/.config/net.imput.helium/NativeMessagingHosts"
)

for DIR in "${HOST_DIRS[@]}"; do
    mkdir -p "$DIR"
    HOST_FILE="$DIR/com.stonespren.heliumsync.json"
    cat <<EOF > "$HOST_FILE"
{
  "name": "com.stonespren.heliumsync",
  "description": "Helium Sync Native Host",
  "path": "$BIN_PATH",
  "type": "stdio",
  "allowed_origins": [
    "chrome-extension://$EXT_ID/"
  ]
}
EOF
done

echo -e "\n${GREEN}Native Messaging Host registered successfully!${NC}"
echo -e "\n${BLUE}=== Setup Complete! ===${NC}"
echo "1. Click the Helium Sync icon in your browser's toolbar."
echo "2. Click 'Sync Now' to start synchronizing your profile to your private Git repo!"

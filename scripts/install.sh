#!/bin/bash

set -e

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m'

# Determine project root
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

echo -e "${BLUE}=======================================${NC}"
echo -e "${BLUE}    Helium Sync All-In-One Installer   ${NC}"
echo -e "${BLUE}=======================================${NC}"

# 1. Dependency Management
echo -e "\n${GREEN}[1/5] Detecting System & Installing Dependencies...${NC}"
if [ -f /etc/arch-release ] || [ -f /etc/artix-release ]; then
    echo "Arch-based system detected."
    ARCH_DEPS="go nodejs npm xdg-utils"
    if pacman -Si libayatana-appindicator-gtk3 > /dev/null 2>&1; then
        ARCH_DEPS="$ARCH_DEPS libayatana-appindicator-gtk3"
    elif pacman -Si libappindicator-gtk3 > /dev/null 2>&1; then
        ARCH_DEPS="$ARCH_DEPS libappindicator-gtk3"
    fi
    sudo pacman -S --needed --noconfirm $ARCH_DEPS
elif [ -f /etc/debian_version ]; then
    echo "Debian/Ubuntu-based system detected."
    sudo apt-get update && sudo apt-get install -y libayatana-appindicator3-dev golang nodejs npm xdg-utils
elif [ -f /etc/fedora-release ]; then
    echo "Fedora-based system detected."
    sudo dnf install -y libayatana-appindicator3-devel golang nodejs npm xdg-utils
else
    echo -e "${RED}Warning: Unsupported OS. Please ensure Go, Node, and libayatana-appindicator3 are installed manually.${NC}"
fi

# 2. Build Go Engine
echo -e "\n${GREEN}[2/5] Building Go Engine...${NC}"
cd "$PROJECT_ROOT"
go mod tidy
go build -o helium-sync ./cmd/helium-sync
BIN_PATH="$(pwd)/helium-sync"

# Create wrapper
cat <<EOF > "$PROJECT_ROOT/helium-sync-wrapper.sh"
#!/bin/bash
export SSH_AUTH_SOCK=\$HOME/.1password/agent.sock
$BIN_PATH native-host
EOF
chmod +x "$PROJECT_ROOT/helium-sync-wrapper.sh"

# 3. Build Extension
echo -e "\n${GREEN}[3/5] Building Browser Extension...${NC}"
cd "$PROJECT_ROOT/extension"
npm install
npm run build
EXT_PATH="$(pwd)/.output/chrome-mv3"

# 4. Configuration Wizard
echo -e "\n${GREEN}[4/5] Configuration${NC}"
mkdir -p ~/.config/helium-sync
CONFIG_FILE="$HOME/.config/helium-sync/config.json"

# Try to load existing config if it exists
if [ -f "$CONFIG_FILE" ]; then
    echo "Found existing configuration."
    EXISTING_URL=$(grep -oP '"git_url": "\K[^"]+' "$CONFIG_FILE" || echo "")
    EXISTING_KEY=$(grep -oP '"sync_key": "\K[^"]+' "$CONFIG_FILE" || echo "")
fi

read -p "Enter your private Git Repository URL [${EXISTING_URL}]: " GIT_URL
GIT_URL=${GIT_URL:-$EXISTING_URL}

if [ ! -z "$EXISTING_KEY" ]; then
    echo -e "Existing Sync Key found. ${BLUE}(Hidden for security)${NC}"
    read -p "Do you want to update the Sync Key? (y/N): " UPDATE_KEY
    if [[ "$UPDATE_KEY" =~ ^[Yy]$ ]]; then
        echo -n "Enter a new private Sync Key: "
        read -s SYNC_KEY
        echo ""
    else
        SYNC_KEY=$EXISTING_KEY
    fi
else
    echo -n "Enter a private Sync Key (End-to-End Encryption): "
    read -s SYNC_KEY
    echo ""
fi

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

# Migrate secrets to system keyring and clear plain-text fields
"$BIN_PATH" --migrate-config

# 5. Browser Registration
echo -e "\n${GREEN}[5/5] Registering with Browsers...${NC}"
echo "Please ensure the extension is loaded in your browser."
echo "1. Go to chrome://extensions"
echo "2. Load Unpacked: $EXT_PATH"
echo ""
read -p "Paste the Extension ID here: " EXT_ID

if [ ! -z "$EXT_ID" ]; then
    HOST_DIRS=(
      "$HOME/.config/google-chrome/NativeMessagingHosts"
      "$HOME/.config/BraveSoftware/Brave-Browser/NativeMessagingHosts"
      "$HOME/.config/net.imput.helium/NativeMessagingHosts"
      "$HOME/.config/chromium/NativeMessagingHosts"
    )

    for DIR in "${HOST_DIRS[@]}"; do
        mkdir -p "$DIR"
        HOST_FILE="$DIR/com.stonespren.heliumsync.json"
        cat <<EOF > "$HOST_FILE"
{
  "name": "com.stonespren.heliumsync",
  "description": "Helium Sync Native Host",
  "path": "$PROJECT_ROOT/helium-sync-wrapper.sh",
  "type": "stdio",
  "allowed_origins": [
    "chrome-extension://$EXT_ID/"
  ]
}
EOF
    done
fi

# Setup autostart
if [ -f "$PROJECT_ROOT/scripts/setup-tray-autostart.sh" ]; then
    bash "$PROJECT_ROOT/scripts/setup-tray-autostart.sh"
else
    echo -e "${RED}Warning: setup-tray-autostart.sh not found.${NC}"
fi

echo -e "\n${BLUE}=== Setup Complete! ===${NC}"
echo "The Tray Icon has been started and set to autostart on login."
echo "You can now sync via the browser extension or system tray."

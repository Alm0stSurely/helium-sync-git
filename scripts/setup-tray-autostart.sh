#!/bin/bash

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
BIN_PATH="$PROJECT_ROOT/helium-sync"
AUTOSTART_DIR="$HOME/.config/autostart"
DESKTOP_FILE="$AUTOSTART_DIR/helium-sync-tray.desktop"

# 1. Create Desktop Entry
mkdir -p "$AUTOSTART_DIR"

cat <<EOF > "$DESKTOP_FILE"
[Desktop Entry]
Type=Application
Exec=$BIN_PATH tray
Hidden=false
NoDisplay=false
X-GNOME-Autostart-enabled=true
Name[en_GB]=Helium Sync Tray
Name=Helium Sync Tray
Comment[en_GB]=Helium browser synchronization service
Comment=Helium browser synchronization service
Icon=system-run
EOF

chmod +x "$DESKTOP_FILE"

# 2. Start the tray now if not running
if ! pgrep -a "helium-sync" | grep "tray" > /dev/null; then
    echo "Starting tray icon..."
    nohup "$BIN_PATH" tray > /dev/null 2>&1 &
fi

echo "Tray icon set to autostart on login."

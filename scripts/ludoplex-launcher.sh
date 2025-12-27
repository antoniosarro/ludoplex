#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SOCKET_PATH="${XDG_RUNTIME_DIR:-/tmp}/ludoplex.sock"
PID_FILE="${XDG_RUNTIME_DIR:-/tmp}/ludoplex.pid"

start_daemon() {
    if [ -S "$SOCKET_PATH" ]; then
        # Check if daemon is actually running
        if ludoplex-client -action ping &>/dev/null; then
            echo "Daemon already running"
            return 0
        else
            # Stale socket, remove it
            rm -f "$SOCKET_PATH"
        fi
    fi

    echo "Starting ludoplexd..."
    ludoplexd --preload-cache &
    DAEMON_PID=$!
    echo "$DAEMON_PID" > "$PID_FILE"

    # Wait for socket to be created
    for i in {1..30}; do
        if [ -S "$SOCKET_PATH" ]; then
            echo "Daemon started (PID: $DAEMON_PID)"
            return 0
        fi
        sleep 0.1
    done

    echo "Failed to start daemon"
    return 1
}

start_ui() {
    echo "Starting UI..."
    cd "${SCRIPT_DIR}/../ui" 2>/dev/null || cd "$(dirname "$0")/../ui"
    exec ags run .
}

stop_all() {
    echo "Stopping Ludoplex..."
    
    # Try graceful shutdown via IPC
    if [ -S "$SOCKET_PATH" ]; then
        ludoplex-client -action shutdown &>/dev/null || true
        sleep 0.5
    fi

    # Kill daemon if still running
    if [ -f "$PID_FILE" ]; then
        PID=$(cat "$PID_FILE")
        if kill -0 "$PID" 2>/dev/null; then
            kill "$PID" 2>/dev/null || true
        fi
        rm -f "$PID_FILE"
    fi

    # Cleanup socket
    rm -f "$SOCKET_PATH"

    echo "Stopped"
}

case "${1:-start}" in
    start)
        start_daemon
        start_ui
        ;;
    daemon)
        start_daemon
        ;;
    ui)
        start_ui
        ;;
    stop)
        stop_all
        ;;
    restart)
        stop_all
        sleep 1
        start_daemon
        start_ui
        ;;
    *)
        echo "Usage: $0 {start|daemon|ui|stop|restart}"
        exit 1
        ;;
esac
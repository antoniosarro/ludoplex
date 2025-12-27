# Ludoplex

A Warframe fissure reward overlay for Linux/Wayland. Scans your screen during relic reward selection and displays real-time platinum prices from warframe.market.

![Wayland](https://img.shields.io/badge/Wayland-only-blue)
![Go](https://img.shields.io/badge/Go-1.25-00ADD8)
![TypeScript](https://img.shields.io/badge/TypeScript-AGS-3178C6)
![Nix](https://img.shields.io/badge/Nix-flake-5277C3)

## What it does

When you're at the fissure reward selection screen in Warframe, Ludoplex:

1. Captures your screen using `grim`
2. Runs OCR (Tesseract) to detect item names
3. Fetches current market prices from warframe.market API
4. Displays an overlay with platinum values, ducats, and trade volume

## Tech Stack

**Backend (Go)**
- Screen capture via `grim` (Wayland screenshot tool)
- OCR using Tesseract (`gosseract`)
- Market data from warframe.market API with caching
- Unix socket IPC for frontend communication

**Frontend (TypeScript)**
- Built with [AGS](https://github.com/Aylur/ags) (Astal GJS Shell)
- GTK4 overlay window
- Communicates with backend via Unix socket

**Build System**
- Nix flake for reproducible builds
- Home Manager & NixOS modules included

## Architecture
```
┌─────────────────┐     Unix Socket       ┌─────────────────┐
│   ludoplex-ui   │ ◄───────────────────► │    ludoplexd    │
│   (AGS/GTK4)    │    JSON-RPC IPC       │   (Go daemon)   │
└─────────────────┘                       └────────┬────────┘
                                                   │
                            ┌──────────────────────┼──────────────────────┐
                            │                      │                      │
                            ▼                      ▼                      ▼
                       ┌───────────┐         ┌───────────┐           ┌───────────┐
                       │   grim    │         │ Tesseract │           │  Market   │
                       │ (capture) │         │   (OCR)   │           │   API     │
                       └───────────┘         └───────────┘           └───────────┘
```

The daemon (`ludoplexd`) runs in the background and exposes actions via Unix socket:
- `scan_reward` - Capture and analyze reward screen
- `get_price` - Look up item price
- `search_items` - Search market database

The UI (`ludoplex-ui`) connects to the socket, triggers scans (via keybind), and renders the overlay.

## Quick Start
```bash
# With Nix flakes
nix run github:antoniosarro/ludoplex

# Or build locally
make build
./build/ludoplexd &
cd ui && ags run .
```

## Usage

1. Start Ludoplex before launching Warframe
2. Bind `ludoplex-trigger` (or `ags request scan`) to a key in your WM
3. Press the key when you see the reward selection screen
4. Overlay appears with prices for ~10 seconds

## Requirements

- Wayland compositor (Hyprland, Sway, etc.)
- `grim` for screenshots
- Tesseract with English data

## License

MIT
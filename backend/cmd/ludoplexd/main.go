package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/antoniosarro/ludoplex/internal/capturer"
	"github.com/antoniosarro/ludoplex/internal/ipc"
	"github.com/antoniosarro/ludoplex/internal/scanner"
)

func main() {
	// Flags
	socketPath := flag.String("socket", "", "Unix socket path (default: $XDG_RUNTIME_DIR/ludoplex.sock)")
	noPreprocess := flag.Bool("no-preprocess", false, "Disable image preprocessing")
	noPrices := flag.Bool("no-prices", false, "Disable price enrichment")
	preloadCache := flag.Bool("preload-cache", true, "Preload market cache on startup")
	verbose := flag.Bool("verbose", false, "Enable verbose logging")
	version := flag.Bool("version", false, "Show version and exit")

	flag.Parse()

	// Show version
	if *version {
		fmt.Printf("ludoplexd version %s\n", ipc.Version)
		os.Exit(0)
	}

	fmt.Println("╔═══════════════════════════════════════╗")
	fmt.Println("║       ludoplexd - Ludoplex Daemon     ║")
	fmt.Printf("║              Version %-17s ║\n", ipc.Version)
	fmt.Println("╚═══════════════════════════════════════╝")
	fmt.Println()

	// Create screen capturer
	if *verbose {
		fmt.Println("Initializing screen capturer...")
	}

	cap, err := capturer.New(capturer.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to create screen capturer: %v\n", err)
		fmt.Fprintf(os.Stderr, "\nMake sure you're running on Wayland with grim installed.\n")
		fmt.Fprintf(os.Stderr, "Available backends: %v\n", capturer.AvailableBackends())
		os.Exit(1)
	}

	// Get monitor info
	monitor, err := cap.GetMonitor()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to get monitor info: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Monitor:     %s (%dx%d @ %.0fHz)\n", monitor.Name, monitor.Width, monitor.Height, monitor.RefreshRate)
	fmt.Printf("Compositor:  %s\n", capturer.GetCompositor())

	// Create scanner
	if *verbose {
		fmt.Println("Initializing scanner...")
	}

	scanCfg := scanner.DefaultConfig()
	scanCfg.EnablePreprocessing = !*noPreprocess
	scanCfg.EnablePriceEnrich = !*noPrices

	scan, err := scanner.New(scanCfg, cap)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to create scanner: %v\n", err)
		os.Exit(1)
	}
	defer scan.Close()

	// Preload market cache
	if *preloadCache && !*noPrices {
		fmt.Print("Loading market data... ")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		err := scan.RefreshMarketCache(ctx)
		cancel()

		if err != nil {
			fmt.Printf("failed: %v\n", err)
			fmt.Println("Warning: Price lookups may be slow on first use.")
		} else {
			stats := scan.GetMarketCacheStats()
			fmt.Printf("done (%d items)\n", stats.ItemCount)
		}
	}

	// Create IPC server
	serverCfg := ipc.DefaultConfig()
	if *socketPath != "" {
		serverCfg.SocketPath = *socketPath
	}

	server := ipc.New(serverCfg, scan)

	// Start server
	if err := server.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to start IPC server: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Printf("Socket:      %s\n", server.SocketPath())
	fmt.Println()
	fmt.Println("Ready! Waiting for connections...")
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println()

	// Wait for shutdown signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	<-sigCh

	fmt.Println()
	fmt.Println("Shutting down...")

	if err := server.Stop(); err != nil {
		fmt.Fprintf(os.Stderr, "Error stopping server: %v\n", err)
	}

	fmt.Println("Goodbye!")
}

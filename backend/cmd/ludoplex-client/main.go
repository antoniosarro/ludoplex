package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/antoniosarro/ludoplex/internal/ipc"
)

func main() {
	// Flags
	socketPath := flag.String("socket", "", "Unix socket path (default: $XDG_RUNTIME_DIR/ludoplex.sock)")
	action := flag.String("action", "", "Action to perform: ping, scan, scan_reward, get_price, search, cache_stats, regions, shutdown")
	region := flag.String("region", "reward_screen", "Region to scan")
	itemName := flag.String("item", "", "Item name for get_price")
	query := flag.String("query", "", "Search query for search")
	interactive := flag.Bool("i", false, "Interactive mode")
	pretty := flag.Bool("pretty", true, "Pretty print JSON output")

	flag.Parse()

	// Determine socket path
	sock := *socketPath
	if sock == "" {
		cfg := ipc.DefaultConfig()
		sock = cfg.SocketPath
	}

	// Connect to server
	conn, err := net.Dial("unix", sock)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to %s: %v\n", sock, err)
		fmt.Fprintf(os.Stderr, "Is ludoplexd running?\n")
		os.Exit(1)
	}
	defer conn.Close()

	if *interactive {
		runInteractive(conn, *pretty)
		return
	}

	if *action == "" {
		fmt.Println("Usage: ludoplex-client -action <action> [options]")
		fmt.Println()
		fmt.Println("Actions:")
		fmt.Println("  ping         - Check if server is running")
		fmt.Println("  scan         - Scan a region (use -region)")
		fmt.Println("  scan_reward  - Scan reward screen")
		fmt.Println("  get_price    - Get price for an item (use -item)")
		fmt.Println("  search       - Search items (use -query)")
		fmt.Println("  cache_stats  - Show cache statistics")
		fmt.Println("  regions      - List available regions")
		fmt.Println("  shutdown     - Stop the daemon")
		fmt.Println()
		fmt.Println("Options:")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// Build request
	req := ipc.Request{
		ID:     fmt.Sprintf("cli-%d", time.Now().UnixNano()),
		Action: ipc.Action(*action),
		Params: make(map[string]interface{}),
	}

	switch *action {
	case "scan":
		req.Params["region"] = *region
	case "get_price":
		if *itemName == "" {
			fmt.Fprintf(os.Stderr, "Error: -item is required for get_price\n")
			os.Exit(1)
		}
		req.Params["item_name"] = *itemName
	case "search", "search_items":
		req.Action = ipc.ActionSearchItems
		if *query == "" {
			fmt.Fprintf(os.Stderr, "Error: -query is required for search\n")
			os.Exit(1)
		}
		req.Params["query"] = *query
	}

	// Send request and get response
	resp, err := sendRequest(conn, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Print response
	printResponse(resp, *pretty)

	if !resp.Success {
		os.Exit(1)
	}
}

func runInteractive(conn net.Conn, pretty bool) {
	fmt.Println("Ludoplex Interactive Client")
	fmt.Println("Type 'help' for commands, 'quit' to exit")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	reqNum := 0

	for {
		fmt.Print("ludoplex> ")
		if !scanner.Scan() {
			break
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		cmd := strings.ToLower(parts[0])

		switch cmd {
		case "quit", "exit", "q":
			fmt.Println("Goodbye!")
			return

		case "help", "h", "?":
			printHelp()
			continue

		case "ping":
			sendAndPrint(conn, ipc.Request{
				ID:     fmt.Sprintf("i-%d", reqNum),
				Action: ipc.ActionPing,
			}, pretty)

		case "scan":
			region := "reward_screen"
			if len(parts) > 1 {
				region = parts[1]
			}
			sendAndPrint(conn, ipc.Request{
				ID:     fmt.Sprintf("i-%d", reqNum),
				Action: ipc.ActionScan,
				Params: map[string]interface{}{"region": region},
			}, pretty)

		case "reward":
			sendAndPrint(conn, ipc.Request{
				ID:     fmt.Sprintf("i-%d", reqNum),
				Action: ipc.ActionScanReward,
			}, pretty)

		case "price":
			if len(parts) < 2 {
				fmt.Println("Usage: price <item name>")
				continue
			}
			itemName := strings.Join(parts[1:], " ")
			sendAndPrint(conn, ipc.Request{
				ID:     fmt.Sprintf("i-%d", reqNum),
				Action: ipc.ActionGetPrice,
				Params: map[string]interface{}{"item_name": itemName},
			}, pretty)

		case "search":
			if len(parts) < 2 {
				fmt.Println("Usage: search <query>")
				continue
			}
			query := strings.Join(parts[1:], " ")
			sendAndPrint(conn, ipc.Request{
				ID:     fmt.Sprintf("i-%d", reqNum),
				Action: ipc.ActionSearchItems,
				Params: map[string]interface{}{"query": query, "limit": 10},
			}, pretty)

		case "cache":
			sendAndPrint(conn, ipc.Request{
				ID:     fmt.Sprintf("i-%d", reqNum),
				Action: ipc.ActionGetCacheStats,
			}, pretty)

		case "refresh":
			sendAndPrint(conn, ipc.Request{
				ID:     fmt.Sprintf("i-%d", reqNum),
				Action: ipc.ActionRefreshCache,
			}, pretty)

		case "regions":
			sendAndPrint(conn, ipc.Request{
				ID:     fmt.Sprintf("i-%d", reqNum),
				Action: ipc.ActionGetRegions,
			}, pretty)

		case "monitor":
			sendAndPrint(conn, ipc.Request{
				ID:     fmt.Sprintf("i-%d", reqNum),
				Action: ipc.ActionGetMonitor,
			}, pretty)

		case "shutdown":
			sendAndPrint(conn, ipc.Request{
				ID:     fmt.Sprintf("i-%d", reqNum),
				Action: ipc.ActionShutdown,
			}, pretty)
			return

		default:
			fmt.Printf("Unknown command: %s (type 'help' for commands)\n", cmd)
			continue
		}

		reqNum++
	}
}

func printHelp() {
	fmt.Println("Commands:")
	fmt.Println("  ping              - Check server status")
	fmt.Println("  scan [region]     - Scan a region (default: reward_screen)")
	fmt.Println("  reward            - Scan reward screen")
	fmt.Println("  price <item>      - Get price for an item")
	fmt.Println("  search <query>    - Search for items")
	fmt.Println("  cache             - Show cache statistics")
	fmt.Println("  refresh           - Refresh market cache")
	fmt.Println("  regions           - List available regions")
	fmt.Println("  monitor           - Show monitor info")
	fmt.Println("  shutdown          - Stop the daemon")
	fmt.Println("  quit              - Exit client")
	fmt.Println()
}

func sendAndPrint(conn net.Conn, req ipc.Request, pretty bool) {
	resp, err := sendRequest(conn, req)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	printResponse(resp, pretty)
}

func sendRequest(conn net.Conn, req ipc.Request) (ipc.Response, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return ipc.Response{}, fmt.Errorf("failed to marshal request: %w", err)
	}

	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if _, err := conn.Write(append(data, '\n')); err != nil {
		return ipc.Response{}, fmt.Errorf("failed to send request: %w", err)
	}

	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	reader := bufio.NewReader(conn)
	line, err := reader.ReadBytes('\n')
	if err != nil {
		return ipc.Response{}, fmt.Errorf("failed to read response: %w", err)
	}

	var resp ipc.Response
	if err := json.Unmarshal(line, &resp); err != nil {
		return ipc.Response{}, fmt.Errorf("failed to parse response: %w", err)
	}

	return resp, nil
}

func printResponse(resp ipc.Response, pretty bool) {
	if pretty {
		if resp.Success {
			fmt.Println("Success")
			if resp.Data != nil {
				data, _ := json.MarshalIndent(resp.Data, "  ", "  ")
				fmt.Printf("  %s\n", data)
			}
		} else {
			fmt.Println("✗ Error")
			if resp.Error != nil {
				fmt.Printf("  Code: %s\n", resp.Error.Code)
				fmt.Printf("  Message: %s\n", resp.Error.Message)
				if resp.Error.Details != "" {
					fmt.Printf("  Details: %s\n", resp.Error.Details)
				}
			}
		}
	} else {
		data, _ := json.Marshal(resp)
		fmt.Println(string(data))
	}
	fmt.Println()
}

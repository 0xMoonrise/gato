package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/0xMoonrise/gato/internal/config"
	"github.com/0xMoonrise/gato/internal/listener"
	"github.com/0xMoonrise/gato/internal/transfer"
	"github.com/spf13/cobra"
)

var (
	cfg        *config.Config
	configPath string
	host       string
	port       string
	iface      string
	selected   int
)

var rootCmd = &cobra.Command{
	Use:   "gato [host] [port]",
	Short: "Reverse shell handler with file transfer",
	Long: `Gato is a reverse shell handler that provides:
  - Interactive PTY shell
  - File upload/download (get/put)
  - Multiple reverse shell helpers
  - Configurable via TOML`,
	Run: func(cmd *cobra.Command, args []string) {
		var err error
		cfg, err = config.Load(configPath)
		if err != nil {
			log.Fatal(err)
		}

		if len(args) >= 2 {
			cfg.Listener.Host = args[0]
			cfg.Listener.Port = args[1]
		} else if len(args) == 1 {
			cfg.Listener.Port = args[0]
		}

		if cmd.Flags().Changed("host") {
			cfg.Listener.Host = host
		}
		if cmd.Flags().Changed("port") {
			cfg.Listener.Port = port
		}
		if cmd.Flags().Changed("iface") {
			cfg.Interface.Name = iface
		}
		if cmd.Flags().Changed("select") {
			cfg.Rever.Selected = selected
		}

		if err := transfer.ConfigIP(cfg); err != nil {
			log.Fatal(err)
		}

		ip := transfer.IP()
		log.Printf("Interface: %s (%s)", cfg.Interface.Name, ip)

		showReverseHelper(ip)

		if err := listener.Listen(cfg.Listener.Host, cfg.Listener.Port); err != nil {
			log.Fatal(err)
		}
	},
}

var reversCmd = &cobra.Command{
	Use:   "revers",
	Short: "List available reverse shell commands",
	Run: func(cmd *cobra.Command, args []string) {
		var err error
		cfg, err = config.Load(configPath)
		if err != nil {
			log.Fatal(err)
		}

		listReverseShells()
		os.Exit(0)
	},
}

func execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "config.toml", "Path to config file")
	rootCmd.PersistentFlags().StringVarP(&host, "host", "H", "", "Host to listen on")
	rootCmd.PersistentFlags().StringVarP(&port, "port", "p", "", "Port to listen on")
	rootCmd.PersistentFlags().StringVarP(&iface, "iface", "i", "", "Interface for file transfers")
	rootCmd.PersistentFlags().IntVarP(&selected, "select", "s", -1, "Select reverse shell helper by index")

	rootCmd.AddCommand(reversCmd)
}

func showReverseHelper(ip string) {
	if len(cfg.Rever.Revers) == 0 {
		log.Println("[WARNING] No reverse shells configured in config.toml")
		return
	}

	if selected != -1 {
		cfg.Rever.Selected = selected
	}

	if cfg.Rever.Selected < 0 || cfg.Rever.Selected >= len(cfg.Rever.Revers) {
		log.Printf("[WARNING] Invalid reverse shell index: %d (valid: 0-%d)",
			cfg.Rever.Selected, len(cfg.Rever.Revers)-1)
		log.Println("[INFO] Use 'gato revers' to see available shells")
		log.Println("[INFO] Use '--select <n>' to choose one")
		return
	}

	shell := cfg.Rever.Revers[cfg.Rever.Selected]
	if shell == "" {
		log.Printf("[WARNING] Reverse shell [%d] is empty", cfg.Rever.Selected)
		return
	}

	if strings.Contains(shell, "%s") {
		fmt.Printf("%s\n", fmt.Sprintf(shell, ip, cfg.Listener.Port))
	} else {
		log.Println("[WARNING] Cannot show the reverse shell check the config.toml")
	}
}

func listReverseShells() {
	if len(cfg.Rever.Revers) == 0 {
		fmt.Println("No reverse shells configured.")
		return
	}

	fmt.Println("\nAvailable reverse shells:")
	fmt.Println(strings.Repeat("─", 70))

	for i, rever := range cfg.Rever.Revers {
		marker := " "
		if i == cfg.Rever.Selected {
			marker = "*"
		}

		display := rever
		const maxLen = 60
		if len(display) > maxLen {
			display = display[:maxLen] + "..."
		}

		if rever == "" {
			display = "(empty)"
		}

		fmt.Printf(" [%s] %d: %s\n", marker, i, display)
	}

	fmt.Println(strings.Repeat("─", 70))
	fmt.Println(" * = currently selected")
	fmt.Printf("\nUsage: gato --select <n>\n\n")
}

package cli

import (
	"fmt"
	"math"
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
	Version: config.VERSION,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		cfg, err = config.Load(configPath)
		return err
	},
	Run: func(cmd *cobra.Command, args []string) {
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
			cfg.Log.Error(err.Error())
			return
		}

		ip := transfer.IP()
		cfg.Log.Infof("Interface: %s (%s)", cfg.Interface.Name, ip)
		showReverseHelper(ip, cmd.Name())

		if err := listener.Listen(cfg); err != nil {
			cfg.Log.Error(err.Error())
			return
		}
	},
}

var reversCmd = &cobra.Command{
	Use:   "revers",
	Short: "List available reverse shell commands",
	Run: func(cmd *cobra.Command, args []string) {
		listReverseShells(cmd.CommandPath())
		os.Exit(0)
	},
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "Path to config file")
	rootCmd.PersistentFlags().StringVarP(&host, "host", "H", "", "Host to listen on")
	rootCmd.PersistentFlags().StringVarP(&port, "port", "p", "", "Port to listen on")
	rootCmd.PersistentFlags().StringVarP(&iface, "iface", "i", "", "Interface for file transfers")
	rootCmd.PersistentFlags().IntVarP(&selected, "select", "s", -1, "Select reverse shell helper by index")

	rootCmd.AddCommand(reversCmd)
}

func showReverseHelper(ip string, nameCmd string) {
	if len(cfg.Rever.Revers) == 0 {
		cfg.Log.Warningf("No reverse shells configured in %s", config.ConfigFilename)
		return
	}

	if selected != -1 {
		cfg.Rever.Selected = selected
	}

	if cfg.Rever.Selected < 0 || cfg.Rever.Selected >= len(cfg.Rever.Revers) {
		cfg.Log.Warningf("Invalid reverse shell index: %d (valid: 0-%d)",
			cfg.Rever.Selected, len(cfg.Rever.Revers)-1)
		cfg.Log.Infof("Use '%s revers' to see available shells", nameCmd)
		return
	}

	shell := cfg.Rever.Revers[cfg.Rever.Selected]
	if shell == "" {
		cfg.Log.Warningf("Reverse shell [%d] is empty", cfg.Rever.Selected)
		return
	}

	if strings.Contains(shell, "%s") {
		fmt.Printf("%s\n", fmt.Sprintf(shell, ip, cfg.Listener.Port))
	} else {
		cfg.Log.Warningf("Cannot show the reverse shell check the %s", config.ConfigFilename)
	}
}

func listReverseShells(nameCmd string) {
	countRevers := len(cfg.Rever.Revers)
	if countRevers == 0 {
		cfg.Log.Warning("No reverse shells configured.")
		return
	}

	fmt.Println("\nAvailable reverse shells from: " + config.ConfigFilename)
	digits := math.Floor(math.Log10(math.Abs(float64(countRevers)))) + 1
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

		fmt.Printf("[%s] %*d: %s\n", marker, int(digits), i, display)
	}

	fmt.Println("* = currently selected")
	fmt.Printf("\nUsage: %s -s, --select int\n\n", nameCmd)
}

func Execute() error {
	return rootCmd.Execute()
}

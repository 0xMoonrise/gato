package cli

import (
	"fmt"
	"os"

	"github.com/0xMoonrise/gato/internal/config"
	"github.com/0xMoonrise/gato/internal/network"
	"github.com/0xMoonrise/gato/internal/session"
	"github.com/spf13/cobra"
)

type application struct {
	configPath string
	host       string
	port       string
	iface      string
	selected   int
	cfg        *config.Config
}

func Execute() error {
	app := &application{}
	return app.rootCommand().Execute()
}

func (a *application) rootCommand() *cobra.Command {
	command := &cobra.Command{
		Use:     "gato [host] [port]",
		Short:   "Reverse shell handler with file transfer",
		Long: `Gato is a reverse shell handler that provides:
  - Interactive PTY shell
  - File upload/download (get/put)
  - Multiple reverse shell helpers
  - Configurable via TOML`,
		Version: config.Version,
		Args:    cobra.MaximumNArgs(2),
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(a.configPath)
			if err != nil {
				return err
			}
			a.cfg = cfg
			return nil
		},
		RunE: a.run,
	}

	flags := command.PersistentFlags()
	flags.StringVarP(&a.configPath, "config", "c", "", "Path to config file")
	flags.StringVarP(&a.host, "host", "H", "", "Host to listen on")
	flags.StringVarP(&a.port, "port", "p", "", "Port to listen on")
	flags.StringVarP(&a.iface, "iface", "i", "", "Interface for file transfers")
	flags.IntVarP(&a.selected, "select", "s", 0, "Select reverse shell helper by index")

	command.AddCommand(a.reverseCommand())

	return command
}

func (a *application) run(cmd *cobra.Command, args []string) error {
	switch len(args) {
	case 2:
		a.cfg.Listener.Host = args[0]
		a.cfg.Listener.Port = args[1]
	case 1:
		a.cfg.Listener.Port = args[0]
	}

	a.applyFlagOverrides(cmd)

	ip, err := network.InterfaceIPv4(a.cfg.Interface.Name)
	if err != nil {
		return fmt.Errorf("resolving interface %q: %w", a.cfg.Interface.Name, err)
	}
	a.cfg.Interface.IP = ip

	a.cfg.Log.Infof("Interface: %s (%s)", a.cfg.Interface.Name, ip)
	printSelectedPayload(a.cfg, cmd.CommandPath())

	if err := session.Serve(a.cfg); err != nil {
		return err
	}

	return nil
}

func (a *application) reverseCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "revers",
		Aliases: []string{"payloads", "shells"},
		Short:   "List available reverse shell helpers",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			a.applyFlagOverrides(cmd)
			listPayloads(os.Stdout, a.cfg.Payloads, cmd.Root().CommandPath())
			return nil
		},
	}
}

func (a *application) applyFlagOverrides(cmd *cobra.Command) {
	flags := cmd.Flags()

	if flags.Changed("host") {
		a.cfg.Listener.Host = a.host
	}
	if flags.Changed("port") {
		a.cfg.Listener.Port = a.port
	}
	if flags.Changed("iface") {
		a.cfg.Interface.Name = a.iface
	}
	if flags.Changed("select") {
		a.cfg.Payloads.Selected = a.selected
	}
}

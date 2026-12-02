package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/0xMoonrise/gato/internal/config"
)

const maxPayloadDisplay = 60

func printSelectedPayload(cfg *config.Config, commandPath string) {
	templates := cfg.Payloads.Templates
	if len(templates) == 0 {
		cfg.Log.Warningf("No reverse shells configured in %s", config.ConfigFilename)
		return
	}

	selected := cfg.Payloads.Selected
	if selected < 0 || selected >= len(templates) {
		cfg.Log.Warningf("Invalid reverse shell index: %d (valid: 0-%d)",
			selected, len(templates)-1)
		cfg.Log.Infof("Use '%s revers' to see available shells", commandPath)
		return
	}

	template := templates[selected]
	if template == "" {
		cfg.Log.Warningf("Reverse shell [%d] is empty", selected)
		return
	}

	rendered, err := renderPayload(template, cfg.Interface.IP, cfg.Listener.Port)
	if err != nil {
		cfg.Log.Warningf("Cannot render reverse shell [%d]: %v", selected, err)
		return
	}

	fmt.Println(rendered)
}

func listPayloads(w io.Writer, payloads config.PayloadConfig, commandPath string) {
	templates := payloads.Templates
	if len(templates) == 0 {
		fmt.Fprintln(w, "No reverse shells configured.")
		return
	}

	fmt.Fprintln(w, "\nAvailable reverse shells from: "+config.ConfigFilename)

	indexWidth := len(strconv.Itoa(len(templates) - 1))
	for index, template := range templates {
		marker := " "
		if index == payloads.Selected {
			marker = "*"
		}

		display := template
		if template == "" {
			display = "(empty)"
		} else {
			display = truncate(display, maxPayloadDisplay)
		}

		fmt.Fprintf(w, "[%s] %*d: %s\n", marker, indexWidth, index, display)
	}

	fmt.Fprintln(w, "* = currently selected")
	fmt.Fprintf(w, "\nUsage: %s -s, --select int\n\n", commandPath)
}

func renderPayload(template string, host string, port string) (string, error) {
	placeholders := strings.Count(template, "%s")
	switch {
	case placeholders == 0:
		return "", fmt.Errorf("missing %%s placeholder")
	case placeholders > 2:
		return "", fmt.Errorf("too many %%s placeholders: %d", placeholders)
	}

	args := []any{host}
	if placeholders == 2 {
		args = append(args, port)
	}

	return fmt.Sprintf(template, args...), nil
}

func truncate(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max]) + "..."
}

package transfer

import (
	"fmt"
	"strings"
)

type remoteBridge interface {
	DownloadCommand(remoteFile string, host string, port int) string
	UploadCommand(remoteFile string, host string, port int) string
}

func newRemoteBridge(method string) remoteBridge {
	switch strings.ToLower(strings.TrimSpace(method)) {
	case "netcat", "nc":
		return netcatBridge{}
	default:
		return devTCPBridge{}
	}
}

type devTCPBridge struct{}

func (devTCPBridge) DownloadCommand(remoteFile string, host string, port int) string {
	return fmt.Sprintf("cat %s > /dev/tcp/%s/%d\n", shellQuote(remoteFile), host, port)
}

func (devTCPBridge) UploadCommand(remoteFile string, host string, port int) string {
	return fmt.Sprintf("cat < /dev/tcp/%s/%d > %s\n", host, port, shellQuote(remoteFile))
}

type netcatBridge struct{}

func (netcatBridge) DownloadCommand(remoteFile string, host string, port int) string {
	return fmt.Sprintf("nc %s %d < %s\n", host, port, shellQuote(remoteFile))
}

func (netcatBridge) UploadCommand(remoteFile string, host string, port int) string {
	return fmt.Sprintf("nc %s %d > %s\n", host, port, shellQuote(remoteFile))
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

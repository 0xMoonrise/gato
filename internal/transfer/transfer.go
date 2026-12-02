package transfer

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/0xMoonrise/gato/internal/config"
)

const progressInterval = 100 * time.Millisecond

type Transfer struct {
	cfg    *config.Config
	remote remoteBridge
}

func NewTransfer(cfg *config.Config) *Transfer {
	return &Transfer{
		cfg:    cfg,
		remote: newRemoteBridge(cfg.Transfer.Method),
	}
}

func (t *Transfer) GetFile(remoteFile string, conn net.Conn) {
	ip := t.cfg.Interface.IP
	if ip == "" {
		t.cfg.Log.FWarning(os.Stderr, "No IP configured")
		return
	}

	addr := net.JoinHostPort(ip, t.cfg.Transfer.ListenPort)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.cfg.Log.FError(os.Stderr, err.Error())
		return
	}
	defer ln.Close()

	port := ln.Addr().(*net.TCPAddr).Port
	localFile := filepath.Base(remoteFile)

	command := t.remote.DownloadCommand(remoteFile, ip, port)
	if _, err := conn.Write([]byte(command)); err != nil {
		t.cfg.Log.FWarningf(os.Stderr, "Cannot start download: %v\r", err)
		return
	}

	t.cfg.Log.FInfof(os.Stdout, "Downloading %s...\r", remoteFile)
	t.setAcceptDeadline(ln)

	tempConn, err := ln.Accept()
	if err != nil {
		t.cfg.Log.FWarning(os.Stderr, "Timeout waiting for remote host\r")
		return
	}
	defer tempConn.Close()

	file, err := os.Create(localFile)
	if err != nil {
		t.cfg.Log.FWarningf(os.Stderr, "Cannot create %s: %v\r", localFile, err)
		return
	}
	defer file.Close()

	written, err := copyWithProgress(file, tempConn, 0, "Downloading")
	if err != nil {
		t.cfg.Log.FWarningf(os.Stderr, "Download failed: %v\r", err)
		return
	}

	t.cfg.Log.FInfof(os.Stdout, "Downloaded: %s (%d bytes)\r", localFile, written)
}

func (t *Transfer) PutFile(localFile string, conn net.Conn) {
	ip := t.cfg.Interface.IP
	if ip == "" {
		t.cfg.Log.FWarning(os.Stderr, "No IP configured\r")
		return
	}

	file, err := os.Open(localFile)
	if err != nil {
		t.cfg.Log.FWarningf(os.Stderr, "Error opening file: %v\r", err)
		return
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		t.cfg.Log.FWarningf(os.Stderr, "Cannot stat %s: %v\r", localFile, err)
		return
	}

	ln, err := net.Listen("tcp", net.JoinHostPort(ip, "0"))
	if err != nil {
		t.cfg.Log.FWarningf(os.Stderr, "%v\r", err)
		return
	}
	defer ln.Close()

	port := ln.Addr().(*net.TCPAddr).Port
	remoteFile := filepath.Base(localFile)

	command := t.remote.UploadCommand(remoteFile, ip, port)
	if _, err := conn.Write([]byte(command)); err != nil {
		t.cfg.Log.FWarningf(os.Stderr, "Cannot start upload: %v\r", err)
		return
	}

	t.cfg.Log.FInfof(os.Stderr, "Uploading %s (%d bytes)...\r", localFile, stat.Size())
	t.setAcceptDeadline(ln)

	tempConn, err := ln.Accept()
	if err != nil {
		t.cfg.Log.FWarning(os.Stderr, "Remote host didn't connect back\r")
		return
	}
	defer tempConn.Close()

	if _, err := copyWithProgress(tempConn, file, stat.Size(), "Uploading"); err != nil {
		t.cfg.Log.FWarningf(os.Stderr, "Upload failed: %v\r", err)
		return
	}

	if tcpConn, ok := tempConn.(*net.TCPConn); ok {
		tcpConn.CloseWrite()
	}

	t.cfg.Log.FInfof(os.Stdout, "Successfully uploaded: %s\r", remoteFile)
}

func (t *Transfer) setAcceptDeadline(ln net.Listener) {
	if t.cfg.Transfer.TimeoutSeconds <= 0 {
		return
	}

	deadline := time.Now().Add(time.Duration(t.cfg.Transfer.TimeoutSeconds) * time.Second)
	if tcpListener, ok := ln.(*net.TCPListener); ok {
		tcpListener.SetDeadline(deadline)
	}
}

func copyWithProgress(dst io.Writer, src io.Reader, total int64, label string) (int64, error) {
	buf := make([]byte, 32*1024)
	var written int64
	lastUpdate := time.Now()

	for {
		n, readErr := src.Read(buf)
		if n > 0 {
			if _, err := dst.Write(buf[:n]); err != nil {
				return written, fmt.Errorf("write: %w", err)
			}
			written += int64(n)

			if time.Since(lastUpdate) > progressInterval {
				if total > 0 {
					percent := float64(written) / float64(total) * 100
					fmt.Fprintf(os.Stderr, "\r%s: %.0f%% (%s/%s)",
						label, percent, formatSize(written), formatSize(total))
				} else {
					fmt.Fprintf(os.Stderr, "\r%s: %s", label, formatSize(written))
				}
				lastUpdate = time.Now()
			}
		}

		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return written, fmt.Errorf("read: %w", readErr)
		}
	}

	fmt.Fprintf(os.Stderr, "\r\x1b[K")
	return written, nil
}

func formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

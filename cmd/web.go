// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package cmd

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/djlauk/punchcard/server"
	"github.com/djlauk/punchcard/webui"
	"github.com/spf13/cobra"
)

// defaultWebPort is the port of the web view, unless --port or PORT say
// otherwise.
const defaultWebPort = 6006

// webCmd represents the web command
var webCmd = &cobra.Command{
	Use:   "web",
	Short: "Start the web view and open it in the browser",
	Long: `Start the web view on this computer, and open it in the browser.
It uses the same config file and data file as the command line, which can be
used at the same time. Ctrl+C stops it.

The port is --port, else the PORT environment variable, else 6006.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		port, err := webPort(cmd)
		if err != nil {
			return err
		}
		noOpen, err := cmd.Flags().GetBool("no-open")
		if err != nil {
			return err
		}
		dataFile, err := dataFilePath()
		if err != nil {
			return err
		}
		srv, err := server.New(server.Options{DataFile: dataFile, Static: webui.FS()})
		if err != nil {
			return err
		}
		defer srv.Close()

		ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
		if err != nil {
			return fmt.Errorf("port %d is in use: is punchcard web already running? Use --port to choose another one (%w)", port, err)
		}
		// No write timeout: the event streams stay open.
		httpSrv := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
		url := fmt.Sprintf("http://%s/", ln.Addr())
		fmt.Printf("punchcard web view: %s (Ctrl+C to stop)\n", url)
		if !noOpen {
			if err := openBrowser(url); err != nil {
				fmt.Fprintf(os.Stderr, "Could not open the browser (%v); open %s yourself.\n", err, url)
			}
		}

		ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		served := make(chan error, 1)
		go func() { served <- httpSrv.Serve(ln) }()
		select {
		case err := <-served:
			return err
		case <-ctx.Done():
		}
		// End the event streams first, so the shutdown doesn't wait for them.
		_ = srv.Close()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpSrv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	},
}

// webPort returns the port of the web view: --port, else the PORT
// environment variable, else defaultWebPort.
func webPort(cmd *cobra.Command) (int, error) {
	if cmd.Flags().Changed("port") {
		port, err := cmd.Flags().GetInt("port")
		if err != nil {
			return 0, err
		}
		return checkPort(port, "--port")
	}
	if s := os.Getenv("PORT"); s != "" {
		port, err := strconv.Atoi(s)
		if err != nil {
			return 0, fmt.Errorf("invalid PORT %q: use a number from 1 to 65535", s)
		}
		return checkPort(port, "PORT")
	}
	return defaultWebPort, nil
}

func checkPort(port int, source string) (int, error) {
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("invalid %s %d: use a number from 1 to 65535", source, port)
	}
	return port, nil
}

// openBrowser opens url in the default browser.
func openBrowser(url string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		c = exec.Command("open", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }()
	return nil
}

func init() {
	rootCmd.AddCommand(webCmd)
	webCmd.Flags().Int("port", 0, "Port on 127.0.0.1 (default: the PORT environment variable, else 6006)")
	webCmd.Flags().Bool("no-open", false, "Don't open the web view in the browser")
}

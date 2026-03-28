package tailscale

import (
	. "client/models"
	"client/utils"
	"context"
	"fmt"
	"os"
	"time"

	"tailscale.com/tsnet"
)

func StartClient(ctx context.Context, opts ClientOptions) (*TailscaleClient, error) {
	log := utils.NewLogger("tailscale")

	tsLog, err := utils.NewFileLogger("ts-verbose", "tailscale.log")
	if err != nil {
		return nil, fmt.Errorf("failed to create tailscale log file: %w", err)
	}

	tsDir, err := os.MkdirTemp(utils.AppDir, "tsNet-")
	if err != nil {
		return nil, fmt.Errorf("failed to create tailscale state dir: %w", err)
	}
	log(Info, "Using %s as a dedicated state directory", tsDir)

	// --- THE MAGIC TRICK ---
	// Assume failure until the very end. If we fail, wipe the directory.
	success := false
	defer func() {
		if !success {
			log(Debug, "StartClient failed, cleaning up orphaned directory: %s", tsDir)
			if cleanupErr := os.RemoveAll(tsDir); cleanupErr != nil {
				log(Error, "Failed to clean up tsNet state directory: %v", cleanupErr)
			}
		}
	}()

	// Initialize Tailscale client
	tsServer := &tsnet.Server{
		Hostname:  opts.NodeName,
		AuthKey:   opts.AuthKey,
		Ephemeral: true,
		Dir:       tsDir,
		Logf:      tsLog.Logf,
	}

	log(Info, "Establishing VPN connection")
	pollCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	log(Info, "Creating local tailnet client")
	lc, err := tsServer.LocalClient()
	if err != nil {
		log(Error, "Failed to get local Tailscale client: %v", err)
		return nil, err // Return early! The defer handles the cleanup.
	}

	// Poll Tailscale status until connected
	var myTailscaleIP string
	log(Info, "Polling tailscale connection status")
	for {
		status, err := lc.Status(pollCtx)
		if err != nil {
			log(Error, "Tailscale status error: %v", err)
			return nil, err // Return early! The defer handles the cleanup.
		}

		if status.BackendState == "Running" && len(status.TailscaleIPs) > 0 {
			myTailscaleIP = status.TailscaleIPs[0].String()
			log(Info, "✅ Connected to Tailnet! My secure IP is: %s", myTailscaleIP)
			break
		}

		time.Sleep(1 * time.Second)
		log(Debug, "Retrying tailnet status")
	}

	// We made it to the end! Flip the flag so the defer skips the cleanup.
	success = true

	return &TailscaleClient{
		Server: tsServer,
		Dir:    tsDir,
	}, nil
}

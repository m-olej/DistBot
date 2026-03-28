package main

import (
	"client/cmd"
	. "client/models"
	"client/tailscale"
	"client/utils"
	"os"

	"context"
	"os/signal"
	"syscall"
)

const BotAddress = "distbot:50051"

func main() {

	shutdownManager := utils.NewShutdownManager()
	defer shutdownManager.Execute()

	utils.LoggerInit()
	log := utils.NewLogger("main")
	shutdownManager.Add(func() {
		utils.Close()
	})

	opts, err := cmd.Init()
	if err != nil {
		log(Error, "Failed to initialize: ", err.Error())
		return
	}

	log(Info, "Main program init")

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	log(Info, "Starting DistClient with node name: %s", opts.NodeName)

	// 2. Start Tailscale client and connect to Tailnet
	log(Info, "Starting tailnet client")
	tsClient, err := tailscale.StartClient(ctx, *opts)

	if err != nil {
		log(Error, "Failed to start Tailscale client: %v", err)
		return
	}

	shutdownManager.Add(func() {
		log(Info, "Shutting down Tailscale client...")
		err := tsClient.Server.Close()
		if err != nil {
			log(Error, "Error during Tailscale client shutdown: %v", err)
		}
		err = os.RemoveAll(tsClient.Dir)
		if err != nil {
			log(Error, "Failed to cleanup tsNet state directory: %s", tsClient.Dir)
		}
		log(Debug, "Tailscale client shutdown")
	})

	log(Info, "DistClient is up and running! Press Ctrl+C to exit.")

	<-ctx.Done()
}

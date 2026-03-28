package cmd

import (
	"client/models"
	"client/utils"
	"errors"
	"flag"
	"os"
)

// Initialize DistClient program
// - cli flags
// - logger (file)
// Returns:
//
//	nodeName String - The generated node name for the client
//	authKey String - The Tailscale Auth Key provided via command line argument
func Init() (*models.ClientOptions, error) {
	// Parse command line arguments passed to the binary
	authKey := flag.String("authkey", "", "The ephemeral Tailscale Auth Key provided by the Discord Bot")
	flag.Parse()

	if *authKey == "" {
		return nil, errors.New("-authkey required to connect.")
	}

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "worker"
	}

	nodeName := hostname + "-" + utils.RandomString(6)

	return &models.ClientOptions{
		NodeName: nodeName,
		AuthKey:  *authKey,
	}, nil

}

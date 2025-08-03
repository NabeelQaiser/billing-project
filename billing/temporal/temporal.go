package temporal

import (
	"log"
	"sync"

	"go.temporal.io/sdk/client"
)

var (
	temporalClient client.Client
	once           sync.Once
)

// GetTemporalClient returns a singleton instance of the Temporal client
func GetTemporalClient() client.Client {
	once.Do(func() {
		var err error
		temporalClient, err = client.Dial(client.Options{
			HostPort:  "127.0.0.1:7233", // Default Temporal server address
			Namespace: "default",        // Default namespace
		})
		if err != nil {
			log.Fatalf("Failed to create Temporal client: %v", err)
		}
	})

	return temporalClient
}

// CloseTemporalClient closes the Temporal client connection
func CloseTemporalClient() {
	if temporalClient != nil {
		temporalClient.Close()
	}
}

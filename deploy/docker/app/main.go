// Sample consuming service: connects to Gaia over mTLS with the mounted client
// bundle and reads one seeded secret. It prints the value's length, never the value.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/stain-win/gaia/libs/go/client"
)

func main() {
	env := map[string]string{}
	for _, k := range []string{"GAIA_ADDRESS", "GAIA_CA_CERT", "GAIA_CLIENT_CERT", "GAIA_CLIENT_KEY"} {
		if env[k] = os.Getenv(k); env[k] == "" {
			fmt.Fprintf(os.Stderr, "sample-app: %s is not set\n", k)
			os.Exit(1)
		}
	}
	c, err := client.NewClient(client.Config{
		Address:        env["GAIA_ADDRESS"],
		CACertFile:     env["GAIA_CA_CERT"],
		ClientCertFile: env["GAIA_CLIENT_CERT"],
		ClientKeyFile:  env["GAIA_CLIENT_KEY"],
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "sample-app:", err)
		os.Exit(1)
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	value, err := c.GetSecret(ctx, "production", "database_url")
	if err != nil {
		fmt.Fprintln(os.Stderr, "sample-app:", err)
		os.Exit(1)
	}
	if value == "" {
		fmt.Fprintln(os.Stderr, "sample-app: production/database_url is empty")
		os.Exit(1)
	}
	fmt.Printf("sample-app: read production/database_url over mTLS (%d characters)\n", len(value))
}

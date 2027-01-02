package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
)

var (
	overwrite       bool
	exportClient    string
	exportNamespace string
	exportFormat    string
)

// secretsCmd represents the base command for secret management.
var secretsCmd = &cobra.Command{
	Use:   "secrets",
	Short: "Manage secrets in Gaia",
	Long: `The secrets command has two subcommands: 'gaia secrets import <json-file>' bulk-loads
secrets from a JSON file, and 'gaia secrets export' writes stored secrets out as
JSON or YAML.`,
}

// importCmd represents the `secrets import` subcommand.
var importCmd = &cobra.Command{
	Use:   "import [json-file-path]",
	Short: "Bulk import secrets from a JSON file",
	Long: `Imports secrets from a structured JSON file into Gaia.

The JSON file should be structured with client names as top-level keys,
followed by namespaces, and then key-value pairs for the secrets.

Example JSON structure:
{
  "client-app-a": {
    "production": {
      "database_url": "postgres://...",
      "api_key": "secret_prod_key"
    }
  },
  "common": {
    "shared": {
      "global_key": "common_value"
    }
  }
}

Client names, namespaces and secret keys must be 1-63 lowercase letters, digits,
hyphens or underscores, starting and ending with a letter or digit. If one name
breaks the rule, the import lists it and writes nothing.

The import is additive. By default, it will fail if any secret in the file
already exists in the database. Use the --overwrite flag to update existing
secrets with the values from the file.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]

		file, err := os.Open(filePath)
		if err != nil {
			return fmt.Errorf("failed to open file: %w", err)
		}
		defer func() { _ = file.Close() }()

		var secretsData map[string]map[string]map[string]string
		if err := json.NewDecoder(file).Decode(&secretsData); err != nil {
			return fmt.Errorf("failed to parse JSON file: %w", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second) // Longer timeout for potentially large files
		defer cancel()
		cfg := gaiaDaemon.GetConfig()
		conn, err := getClientConn(cfg)
		if err != nil {
			return fmt.Errorf("could not connect to daemon: %w", err)
		}
		defer closeConn(conn)

		client := pb.NewGaiaAdminClient(conn)

		stream, err := client.ImportSecrets(ctx)
		if err != nil {
			return fmt.Errorf("failed to open import stream: %w", err)
		}

		configReq := &pb.ImportSecretsRequest{
			Payload: &pb.ImportSecretsRequest_Config{
				Config: &pb.ImportSecretsConfig{
					Overwrite: overwrite,
				},
			},
		}
		if err := stream.Send(configReq); err != nil {
			return fmt.Errorf("failed to send import config: %w", err)
		}

		fmt.Println("Starting secret import...")

		for clientName, namespaces := range secretsData {
			for namespace, secrets := range namespaces {
				for id, value := range secrets {
					itemReq := &pb.ImportSecretsRequest{
						Payload: &pb.ImportSecretsRequest_Item{
							Item: &pb.ImportSecretItem{
								ClientName: clientName,
								Namespace:  namespace,
								Id:         id,
								Value:      value,
							},
						},
					}
					if err := stream.Send(itemReq); err != nil {
						return fmt.Errorf("failed to send secret on stream: %w", err)
					}
				}
			}
		}
		reply, err := stream.CloseAndRecv()
		if err != nil {
			return fmt.Errorf("import failed: %w", err)
		}

		fmt.Printf("\n✔ Import successful.\n")
		fmt.Printf("  Secrets Imported: %d\n", reply.SecretsImported)
		fmt.Printf("  Message: %s\n", reply.Message)

		return nil
	},
}

func init() {
	secretsCmd.AddCommand(importCmd)
	secretsCmd.AddCommand(exportCmd)

	importCmd.Flags().BoolVar(&overwrite, "overwrite", false, "Overwrite existing secrets with values from the file")

	exportCmd.Flags().StringVar(&exportClient, "client", "", "Export secrets for a specific client (if not specified, exports all clients)")
	exportCmd.Flags().StringVar(&exportNamespace, "namespace", "", "Export secrets from a specific namespace (requires --client)")
	exportCmd.Flags().StringVarP(&exportFormat, "format", "f", "json", "Output format: json or yaml")
}

// exportCmd represents the `secrets export` subcommand.
var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export secrets to JSON or YAML format",
	Long: `Exports secrets from Gaia to a structured JSON or YAML file.

Examples:
  # Export all secrets to JSON (default)
  gaia secrets export > backup.json

  # Export secrets for a specific client
  gaia secrets export --client myapp > myapp-secrets.json

  # Export secrets from a specific namespace
  gaia secrets export --client myapp --namespace production > prod-secrets.json

  # Export in YAML format
  gaia secrets export --format yaml > backup.yaml

The exported file structure:
{
  "client-app-a": {
    "production": {
      "database_url": "postgres://...",
      "api_key": "secret_prod_key"
    }
  }
}

The JSON output can be read back with 'gaia secrets import'. YAML cannot.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if exportNamespace != "" && exportClient == "" {
			return fmt.Errorf("--namespace requires --client to be specified")
		}

		if exportFormat != "json" && exportFormat != "yaml" {
			return fmt.Errorf("invalid format: %s (must be json or yaml)", exportFormat)
		}

		// The flags are fine from here on, so the help would only bury an error.
		cmd.SilenceUsage = true

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute) // Increased timeout for potentially large exports
		defer cancel()

		cfg := gaiaDaemon.GetConfig()
		conn, err := getClientConn(cfg)
		if err != nil {
			return fmt.Errorf("could not connect to daemon: %w", err)
		}
		defer closeConn(conn)

		adminClient := pb.NewGaiaAdminClient(conn)

		return exportSecrets(ctx, adminClient, exportOptions{
			client: exportClient, namespace: exportNamespace, format: exportFormat,
		}, os.Stdout, os.Stderr)
	},
}

// exportOptions selects what an export holds and how it is written.
type exportOptions struct {
	client    string
	namespace string
	format    string
}

// exportSecrets writes the selected secrets to out. A secret that the daemon
// cannot read is named on warn and left out. The export is then still complete
// in form, but the function returns an error, so that nobody takes it for a full
// backup.
func exportSecrets(ctx context.Context, adminClient pb.GaiaAdminClient, opts exportOptions, out, warn io.Writer) error {
	err := writeExport(ctx, adminClient, opts, out, warn)
	var gaiaErr *GaiaError
	if err == nil || errors.As(err, &gaiaErr) {
		return err
	}
	// reportError repeats a plain error on stdout, which is the exported file.
	return NewGaiaError(ErrCodeUnknown, err.Error(), nil)
}

func writeExport(ctx context.Context, adminClient pb.GaiaAdminClient, opts exportOptions, out, warn io.Writer) error {
	var encoder StreamEncoder
	if opts.format == "yaml" {
		encoder = NewYAMLStreamEncoder(out)
	} else {
		encoder = NewJSONStreamEncoder(out)
	}

	if err := encoder.Start(); err != nil {
		return err
	}

	skipped := 0

	// Helper function to process a single client
	processClient := func(clientName string) error {
		if err := encoder.StartClient(clientName); err != nil {
			return err
		}

		stream, err := adminClient.ListSecretsStream(ctx, &pb.ListSecretsRequest{ClientName: clientName, ReportUnreadable: true})
		if err != nil {
			return fmt.Errorf("failed to start stream for client %s: %w", clientName, err)
		}

		// We need to group secrets by namespace as they come in.
		// The stream returns namespace with every secret.
		// Ideally the stream is sorted by namespace?
		// BoltDB iterates by key (client+namespace+secret), so yes, it is sorted by namespace!
		// We can track current namespace change.

		var currentNamespace string
		firstNamespaceProcessed := false

		for {
			resp, err := stream.Recv()
			if err != nil {
				if err == io.EOF {
					break
				}
				return fmt.Errorf("stream error: %w", err)
			}

			// Filter by namespace if specified
			if opts.namespace != "" && resp.Namespace != opts.namespace {
				continue
			}

			if resp.Unreadable {
				skipped++
				_, _ = fmt.Fprintf(warn, "Skipped %s/%s/%s: the daemon cannot decrypt it\n", clientName, resp.Namespace, resp.Secret.Id)
				continue
			}

			if resp.Namespace != currentNamespace || !firstNamespaceProcessed {
				if firstNamespaceProcessed {
					if err := encoder.EndNamespace(); err != nil {
						return err
					}
				}
				if err := encoder.StartNamespace(resp.Namespace); err != nil {
					return err
				}
				currentNamespace = resp.Namespace
				firstNamespaceProcessed = true
			}

			if err := encoder.WriteSecret(resp.Secret.Id, resp.Secret.Value); err != nil {
				return err
			}
		}

		if firstNamespaceProcessed {
			if err := encoder.EndNamespace(); err != nil {
				return err
			}
		}

		return encoder.EndClient()
	}

	if opts.client != "" {
		if err := processClient(opts.client); err != nil {
			return err
		}
	} else {
		listResp, err := adminClient.ListClients(ctx, &pb.ListClientsRequest{})
		if err != nil {
			return fmt.Errorf("failed to list clients: %w", err)
		}

		for _, client := range listResp.Clients {
			if err := processClient(client.Name); err != nil {
				return fmt.Errorf("failed to export client %s: %w", client.Name, err)
			}
		}
	}

	if err := encoder.End(); err != nil {
		return err
	}
	if skipped > 0 {
		return NewGaiaError(ErrCodeUnknown, fmt.Sprintf("the export is incomplete, secrets skipped: %d", skipped), nil).
			withRowHints("cli-export-incomplete", nil)
	}
	return nil
}

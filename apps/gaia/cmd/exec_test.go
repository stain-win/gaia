package cmd

import (
	"slices"
	"strings"
	"testing"

	pb "github.com/stain-win/gaia/apps/gaia/proto"
)

func TestSecretEnvVars_Names(t *testing.T) {
	namespaces := []*pb.Namespace{
		{Name: "production", Secrets: []*pb.Secret{{Id: "database_url", Value: "v1"}, {Id: "api-key", Value: "v2"}}},
		{Name: "third-party", Secrets: []*pb.Secret{{Id: "stripe_key", Value: "v3"}}},
		{Name: "empty"},
	}

	tests := []struct {
		name                     string
		stripPrefix, noNamespace bool
		want                     []string
	}{
		// The first two are what every release up to v0.0.1-rc.17 produces;
		// scripts depend on them, so they must not change.
		{"default", false, false, []string{"GAIA_PRODUCTION_DATABASE_URL=v1", "GAIA_PRODUCTION_API_KEY=v2", "GAIA_THIRD_PARTY_STRIPE_KEY=v3"}},
		{"strip-prefix", true, false, []string{"PRODUCTION_DATABASE_URL=v1", "PRODUCTION_API_KEY=v2", "THIRD_PARTY_STRIPE_KEY=v3"}},
		{"no-namespace", false, true, []string{"GAIA_DATABASE_URL=v1", "GAIA_API_KEY=v2", "GAIA_STRIPE_KEY=v3"}},
		{"both", true, true, []string{"DATABASE_URL=v1", "API_KEY=v2", "STRIPE_KEY=v3"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vars, err := secretEnvVars(namespaces, tt.stripPrefix, tt.noNamespace)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var got []string
			for _, v := range vars {
				got = append(got, v.name+"="+v.value)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSecretEnvVars_NameClash(t *testing.T) {
	staging := &pb.Namespace{Name: "staging", Secrets: []*pb.Secret{{Id: "database_url", Value: "s3cr3t-staging"}}}
	production := &pb.Namespace{Name: "production", Secrets: []*pb.Secret{{Id: "database_url", Value: "s3cr3t-production"}}}

	if _, err := secretEnvVars([]*pb.Namespace{staging, production}, true, false); err != nil {
		t.Errorf("names that include the namespace do not clash: %v", err)
	}

	_, err := secretEnvVars([]*pb.Namespace{staging, production}, true, true)
	if err == nil {
		t.Fatal("expected an error when two secrets get one name")
	}
	if !strings.Contains(err.Error(), "production/database_url and staging/database_url would both be named DATABASE_URL") {
		t.Errorf("the error does not name both secrets: %v", err)
	}
	if strings.Contains(err.Error(), "s3cr3t") {
		t.Errorf("the error leaks a secret value: %v", err)
	}
}

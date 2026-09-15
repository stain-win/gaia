package audit

import (
	"testing"

	pb "github.com/stain-win/gaia/apps/gaia/proto"
)

// TestGetSliceLen verifies WR-05's fix: getSliceLen must actually report the
// length of the three known list-response slice fields it's called for
// (ListClientsResponse.Clients, ListSecretsResponse.Namespaces,
// ListPoliciesResponse.Policies) instead of permanently returning -1, and
// must still return -1 for anything else so callers' ">= 0" guard holds.
func TestGetSliceLen(t *testing.T) {
	tests := []struct {
		name      string
		obj       any
		fieldName string
		want      int
	}{
		{
			name:      "ListClientsResponse.Clients with entries",
			obj:       &pb.ListClientsResponse{Clients: []*pb.Client{{Name: "a"}, {Name: "b"}}},
			fieldName: "Clients",
			want:      2,
		},
		{
			name:      "ListClientsResponse.Clients empty",
			obj:       &pb.ListClientsResponse{},
			fieldName: "Clients",
			want:      0,
		},
		{
			name:      "ListSecretsResponse.Namespaces with entries",
			obj:       &pb.ListSecretsResponse{Namespaces: []*pb.Namespace{{Name: "prod"}}},
			fieldName: "Namespaces",
			want:      1,
		},
		{
			name:      "ListPoliciesResponse.Policies with entries",
			obj:       &pb.ListPoliciesResponse{Policies: []*pb.Policy{{ClientName: "a"}, {ClientName: "b"}, {ClientName: "c"}}},
			fieldName: "Policies",
			want:      3,
		},
		{
			name:      "unrelated field name on a known type returns -1",
			obj:       &pb.ListClientsResponse{Clients: []*pb.Client{{Name: "a"}}},
			fieldName: "Policies",
			want:      -1,
		},
		{
			name:      "unrelated type returns -1",
			obj:       &pb.GetStatusResponse{Status: "running"},
			fieldName: "Clients",
			want:      -1,
		},
		{
			name:      "nil object returns -1",
			obj:       nil,
			fieldName: "Clients",
			want:      -1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := getSliceLen(tc.obj, tc.fieldName); got != tc.want {
				t.Errorf("getSliceLen(%T, %q) = %d, want %d", tc.obj, tc.fieldName, got, tc.want)
			}
		})
	}
}

// TestExtractResponseData_CarriesListCounts verifies the previously-dead
// client_count/namespace_count/policy_count branches in
// extractResponseData now actually populate, now that getSliceLen works.
func TestExtractResponseData_CarriesListCounts(t *testing.T) {
	t.Run("ListClients", func(t *testing.T) {
		data := extractResponseData("/gaia.GaiaAdmin/ListClients", &pb.ListClientsResponse{
			Clients: []*pb.Client{{Name: "a"}, {Name: "b"}},
		})
		if data["client_count"] != 2 {
			t.Errorf("client_count = %v, want 2", data["client_count"])
		}
	})

	t.Run("ListSecrets", func(t *testing.T) {
		data := extractResponseData("/gaia.GaiaAdmin/ListSecrets", &pb.ListSecretsResponse{
			Namespaces: []*pb.Namespace{{Name: "prod"}, {Name: "staging"}, {Name: "common"}},
		})
		if data["namespace_count"] != 3 {
			t.Errorf("namespace_count = %v, want 3", data["namespace_count"])
		}
	})

	t.Run("ListPolicies", func(t *testing.T) {
		data := extractResponseData("/gaia.GaiaAdmin/ListPolicies", &pb.ListPoliciesResponse{
			Policies: []*pb.Policy{{ClientName: "a"}},
		})
		if data["policy_count"] != 1 {
			t.Errorf("policy_count = %v, want 1", data["policy_count"])
		}
	})
}

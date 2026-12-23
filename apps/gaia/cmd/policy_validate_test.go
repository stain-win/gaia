package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPolicyValidate_FailsOnInvalidPolicy(t *testing.T) {
	file := filepath.Join(t.TempDir(), "policy.json")
	for content, wantErr := range map[string]bool{
		`{"client_name":"app","rules":[{"path":"app/*","capabilities":["read"]}]}`:  false,
		`{"client_name":"app","rules":[{"path":"app/*","capabilities":["admin"]}]}`: true,
	} {
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := policyValidateCmd.RunE(policyValidateCmd, []string{file}); (err != nil) != wantErr {
			t.Errorf("policy validate %s = %v, want error %v", content, err, wantErr)
		}
	}
}

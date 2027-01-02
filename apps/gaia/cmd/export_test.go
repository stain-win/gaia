package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"google.golang.org/grpc"
	"gopkg.in/yaml.v3"
)

type exportedSecrets = map[string]map[string]map[string]string

// fakeExportClient answers the two calls an export makes.
type fakeExportClient struct {
	pb.GaiaAdminClient
	clients []string
	secrets map[string][]*pb.ListSecretsStreamResponse
	// oldDaemon ignores report_unreadable, as a daemon before that field does.
	oldDaemon bool
	failure   error
}

func (f *fakeExportClient) ListClients(context.Context, *pb.ListClientsRequest, ...grpc.CallOption) (*pb.ListClientsResponse, error) {
	res := &pb.ListClientsResponse{}
	for _, name := range f.clients {
		res.Clients = append(res.Clients, &pb.Client{Name: name})
	}
	return res, nil
}

func (f *fakeExportClient) ListSecretsStream(_ context.Context, req *pb.ListSecretsRequest, _ ...grpc.CallOption) (grpc.ServerStreamingClient[pb.ListSecretsStreamResponse], error) {
	if f.failure != nil {
		return nil, f.failure
	}
	s := &fakeExportStream{}
	for _, r := range f.secrets[req.ClientName] {
		if !r.Unreadable || (req.ReportUnreadable && !f.oldDaemon) {
			s.left = append(s.left, r)
		}
	}
	return s, nil
}

type fakeExportStream struct {
	grpc.ClientStream
	left []*pb.ListSecretsStreamResponse
}

func (s *fakeExportStream) Recv() (*pb.ListSecretsStreamResponse, error) {
	if len(s.left) == 0 {
		return nil, io.EOF
	}
	r := s.left[0]
	s.left = s.left[1:]
	return r, nil
}

func readable(ns, id, value string) *pb.ListSecretsStreamResponse {
	return &pb.ListSecretsStreamResponse{Namespace: ns, Secret: &pb.Secret{Id: id, Value: value}}
}

func unreadable(ns, id string) *pb.ListSecretsStreamResponse {
	return &pb.ListSecretsStreamResponse{Namespace: ns, Secret: &pb.Secret{Id: id}, Unreadable: true}
}

func parseExport(t *testing.T, format string, data []byte) exportedSecrets {
	t.Helper()
	var got exportedSecrets
	unmarshal := json.Unmarshal
	if format == "yaml" {
		unmarshal = yaml.Unmarshal
	}
	if err := unmarshal(data, &got); err != nil {
		t.Fatalf("the %s export does not parse: %v\n%s", format, err, data)
	}
	return got
}

// Every value must come back from the file as the same text.
func TestExportSecrets_ValuesSurviveTheFile(t *testing.T) {
	values := map[string]string{
		"plain": "hello", "empty": "", "null-char": "a\x00b", "lines": "a\nb\n", "tab": "a\tb", "cr": "a\r\nb",
		"bool": "true", "yes": "yes", "null-word": "null", "octal": "0123", "float": "1e3", "date": "2027-01-02",
		"dash": "- a", "brace": "{a", "star": "*a", "at": "@a", "percent": "%a", "spaces": "  a  ", "tilde": "~",
		"backslash": `a\nb`, "quotes": `"a" 'b'`, "comment": "a #b", "colon": "a: b", "unicode": "žć 🔑 \u2028\u0085\ufeff", "del": "\x7f\x1b",
	}
	for _, format := range []string{"json", "yaml"} {
		t.Run(format, func(t *testing.T) {
			client := &fakeExportClient{clients: []string{"app"}, secrets: map[string][]*pb.ListSecretsStreamResponse{}}
			for id, v := range values {
				client.secrets["app"] = append(client.secrets["app"], readable("prod", id, v))
			}
			var out, warn bytes.Buffer
			if err := exportSecrets(context.Background(), client, exportOptions{format: format}, &out, &warn); err != nil {
				t.Fatal(err)
			}
			got := parseExport(t, format, out.Bytes())["app"]["prod"]
			for id, want := range values {
				if got[id] != want {
					t.Errorf("%s: got %q, want %q", id, got[id], want)
				}
			}
			if warn.Len() != 0 {
				t.Errorf("unexpected warning: %s", warn.String())
			}
		})
	}
}

// Names may look like another YAML type. A reader without a schema must still
// see text.
func TestExportSecrets_YAMLNamesStayText(t *testing.T) {
	client := &fakeExportClient{clients: []string{"123"}, secrets: map[string][]*pb.ListSecretsStreamResponse{
		"123": {readable("true", "null", "v")},
	}}
	var out, warn bytes.Buffer
	if err := exportSecrets(context.Background(), client, exportOptions{format: "yaml"}, &out, &warn); err != nil {
		t.Fatal(err)
	}
	var got any
	if err := yaml.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"123": map[string]any{"true": map[string]any{"null": "v"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

func TestExportSecrets_TellsOfSkippedSecrets(t *testing.T) {
	newClient := func() *fakeExportClient {
		return &fakeExportClient{clients: []string{"app", "web"}, secrets: map[string][]*pb.ListSecretsStreamResponse{
			"app": {unreadable("dev", "first"), readable("prod", "ok", "fine"), unreadable("prod", "zz")},
			"web": {readable("prod", "ok", "fine")},
		}}
	}
	for _, format := range []string{"json", "yaml"} {
		t.Run(format, func(t *testing.T) {
			var out, warn bytes.Buffer
			err := exportSecrets(context.Background(), newClient(), exportOptions{format: format}, &out, &warn)
			if err == nil || !strings.Contains(err.Error(), "the export is incomplete, secrets skipped: 2") {
				t.Errorf("error = %v", err)
			}
			// A plain error is repeated on stdout, which is the exported file.
			var stdout, stderr bytes.Buffer
			reportError(&stdout, &stderr, err)
			if stdout.Len() != 0 {
				t.Errorf("the error ends up in the file: %q", stdout.String())
			}
			if !strings.Contains(stderr.String(), "To fix this") {
				t.Errorf("the error says nothing of a fix: %s", stderr.String())
			}
			for _, name := range []string{"app/dev/first", "app/prod/zz"} {
				if !strings.Contains(warn.String(), name) {
					t.Errorf("the warning does not name %s: %s", name, warn.String())
				}
			}
			want := exportedSecrets{"app": {"prod": {"ok": "fine"}}, "web": {"prod": {"ok": "fine"}}}
			if got := parseExport(t, format, out.Bytes()); !reflect.DeepEqual(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}

	t.Run("another namespace is not reported", func(t *testing.T) {
		var out, warn bytes.Buffer
		client := newClient()
		client.secrets["app"] = client.secrets["app"][:2]
		if err := exportSecrets(context.Background(), client, exportOptions{format: "json", client: "app", namespace: "prod"}, &out, &warn); err != nil {
			t.Error(err)
		}
		if warn.Len() != 0 {
			t.Errorf("unexpected warning: %s", warn.String())
		}
	})

	t.Run("a daemon that cannot report still exports", func(t *testing.T) {
		var out, warn bytes.Buffer
		client := newClient()
		client.oldDaemon = true
		if err := exportSecrets(context.Background(), client, exportOptions{format: "json"}, &out, &warn); err != nil {
			t.Error(err)
		}
	})
}

// What fails on the way must not end up in the exported file either.
func TestExportSecrets_FailureStaysOutOfTheFile(t *testing.T) {
	client := &fakeExportClient{clients: []string{"app"}, failure: errors.New("connection lost")}
	var out, warn, stdout, stderr bytes.Buffer
	err := exportSecrets(context.Background(), client, exportOptions{format: "json"}, &out, &warn)
	if err == nil {
		t.Fatal("no error")
	}
	reportError(&stdout, &stderr, err)
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), "connection lost") {
		t.Errorf("stdout %q, stderr %q", stdout.String(), stderr.String())
	}
}

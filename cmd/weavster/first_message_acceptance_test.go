package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/weavster-dev/weavster/internal/serverconfig"
)

// TestFirstProcessedMessage exercises the getting-started tutorial end to
// end: apply examples/getting-started/hello.yaml via the CLI script, deploy
// and start the flow, send a JSON message through the authenticated API,
// and verify the transformed content and the file destination.
func TestFirstProcessedMessage(t *testing.T) {
	c := startComposed(t, serverconfig.Default(), io.Discard)
	admin := basic(bootstrapAdmin, testAdminPassword)

	raw, err := os.ReadFile("../../examples/getting-started/hello.yaml")
	if err != nil {
		t.Fatal(err)
	}
	outDir := t.TempDir()
	doc := strings.Replace(string(raw), "/tmp/hello", outDir, 1)

	dir := t.TempDir()
	docPath := filepath.Join(dir, "hello.yaml")
	scriptPath := filepath.Join(dir, "setup.txt")
	if err := os.WriteFile(docPath, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	script := "config apply \"" + docPath + "\" first flow\nflow deploy hello\nflow start hello\n"
	if err := os.WriteFile(scriptPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	if code := run([]string{"-a", c.base, "-u", bootstrapAdmin, "-p", testAdminPassword, "-s", scriptPath}, strings.NewReader(""), &out, &errb); code != 0 {
		t.Fatalf("setup script: code %d\nout: %s\nerr: %s", code, out.String(), errb.String())
	}

	code, body, _ := c.do(http.MethodPost, "/api/v1/flows/hello/messages", `{"patient":{"name":"Ada Lovelace","mrn":"12345"}}`, admin)
	if code != http.StatusAccepted {
		t.Fatalf("send: %d %s", code, body)
	}
	var sent struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal([]byte(body), &sent); err != nil || sent.ID == "" || sent.Status != "sent" {
		t.Fatalf("send response: %d %s", code, body)
	}

	code, body, _ = c.do(http.MethodGet, "/api/v1/messages/"+sent.ID+"/content?part=transformed", "", admin)
	if code != http.StatusOK {
		t.Fatalf("transformed: %d %s", code, body)
	}
	var transformed struct {
		Greeting struct {
			To  string `json:"to"`
			MRN string `json:"mrn"`
		} `json:"greeting"`
	}
	if err := json.Unmarshal([]byte(body), &transformed); err != nil ||
		transformed.Greeting.To != "Ada Lovelace" || transformed.Greeting.MRN != "12345" {
		t.Fatalf("transformed content: %s", body)
	}

	written, err := os.ReadFile(filepath.Join(outDir, sent.ID))
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != body {
		t.Errorf("file destination = %s, want %s", written, body)
	}
}

package verify

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifyChecksURLSyntaxWithoutRequiringAvailability(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "resource unavailable", http.StatusGone)
	}))
	defer server.Close()

	file := filepath.Join(t.TempDir(), "presentations.yaml")
	contents := fmt.Sprintf(`- name: A presentation
  description: A description
  date: 2024-01-01
  slides: %s
`, server.URL)
	if err := os.WriteFile(file, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Verify(file); err != nil {
		t.Fatalf("Verify() rejected a syntactically valid URL because it was unavailable: %v", err)
	}
}

func TestVerifyRejectsMalformedURL(t *testing.T) {
	file := filepath.Join(t.TempDir(), "presentations.yaml")
	contents := `- name: A presentation
  description: A description
  date: 2024-01-01
  slides: not-an-absolute-url
`
	if err := os.WriteFile(file, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := Verify(file); err == nil {
		t.Fatal("Verify() accepted a relative slides URL")
	}
}

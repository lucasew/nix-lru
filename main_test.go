package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestPathTraversalVulnerability(t *testing.T) {
	// Setup temporary state directory
	stateDir, err := os.MkdirTemp("", "lrucache_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(stateDir)

	// Create a secret file OUTSIDE the state directory
	secretDir, err := os.MkdirTemp("", "secret_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(secretDir)
	secretFile := secretDir + "/secret.txt"
	err = os.WriteFile(secretFile, []byte("SUPER_SECRET_DATA"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	lru := NewLRUCache(stateDir)

	// Construct malicious URL
	// We need to traverse up from stateDir/nar to root, then down to secretFile.
	dummyHash := "0000000000000000000000000000000000000000000000000000"
	// The regex matches /nar/([a-z0-9]{52}.nar.*)
	// So the capture group is 0...0.nar/../../../../../../../../../../../../../../../../<secretFile>
	traversal := "/../../../../../../../../../../../../../../../../" + secretFile
	urlPath := "/nar/" + dummyHash + ".nar" + traversal

	req, err := http.NewRequest("GET", urlPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Manually set RequestURI because ServeHTTP relies on it,
	// and http.NewRequest doesn't set it (it's set by the server).
	req.RequestURI = req.URL.String()

	rr := httptest.NewRecorder()
	lru.ServeHTTP(rr, req)

	resp := rr.Result()
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == 200 {
		if strings.Contains(string(body), "SUPER_SECRET_DATA") {
			t.Fatalf("VULNERABILITY EXPLOITED: Accessed secret file content! Status: %d Body: %s", resp.StatusCode, body)
		}
		t.Logf("Response 200 OK but content mismatch: %s", body)
	} else {
		t.Logf("Secure response: %d", resp.StatusCode)
	}
}

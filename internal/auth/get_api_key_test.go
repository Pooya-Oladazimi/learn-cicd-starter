package auth

import (
	"net/http"
	"strings"
	"testing"
)

func TestGetApiKey(t *testing.T) {
	header := http.Header{}
	_, err := GetAPIKey(header)
	if err == nil {
		t.Fatal("function does not fail when Authorization key is missing.")
	}
	if !strings.Contains(err.Error(), "no authorization") {
		t.Fatal("function does not return the correct error when Authorization key is missing.")
	}
	header.Set("Authorization", "1234")
	_, err = GetAPIKey(header)
	if err == nil {
		t.Fatal("function does not fail when Authorization key exists but does not start with ApiKey.")
	}
	if !strings.Contains(err.Error(), "malformed authorization") {
		t.Fatal("function does not return the correct error when Authorization key does not start with ApiKey.")
	}
	header.Set("Authorization", "ApiKey 1234")
	key, err := GetAPIKey(header)
	if err != nil {
		t.Fatal("Function failed to parse the ApiKey.")
	}
	if key != "1234" {
		t.Fatal("Function returned the wrong ApiKey.")
	}
}

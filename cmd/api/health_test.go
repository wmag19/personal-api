package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleHealth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(HandleHealth))
	resp, err := http.Get(server.URL)

	if err != nil {
		t.Error(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("wanted 200 got %d", resp.StatusCode)
	}
	expected := "Healthy"

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Error(err)
	}
	if string(b) != "Healthy" {
		t.Errorf("invalid response %s wanted %s", b, expected)
	}
}

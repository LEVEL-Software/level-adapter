package repositories

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSourceDoesNotFollowRedirects(t *testing.T) {
	redirected := false
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { redirected = true }))
	defer other.Close()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	}))
	defer upstream.Close()
	client, err := NewSourceSystemClient(upstream.URL, "test", "123", "secret", time.Second, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Claims(context.Background(), []byte(`{"bsn":"123456789"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusTemporaryRedirect || redirected {
		t.Fatal("source redirect was followed")
	}
}

package netsuite

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// noContentClient returns a client against a server that answers every request
// with status and no body or Content-Type, and a Location header for a 204 as
// NetSuite sends it
func noContentClient(t *testing.T, status int) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status == http.StatusNoContent {
			w.Header().Set("Location", "https://123-sb1.suitetalk.api.netsuite.com"+r.URL.Path+"/19993114")
		}
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)

	client := NewClient(nil)
	client.SetBaseURL(srv.URL)
	return client
}

// as NetSuite answers a created record
func TestPostNoContentIsSuccess(t *testing.T) {
	req := noContentClient(t, http.StatusNoContent).NewInvoicePostRequest()
	req.RequestBody().ExternalID = "inv-1"
	resp, err := req.Do(context.Background())
	if err != nil {
		t.Fatalf("want no error for a 204 without a body, got %v", err)
	}
	if resp.ID != "19993114" {
		t.Errorf("want the id from the Location header, got %q", resp.ID)
	}
}

func TestCreditMemoPostReturnsID(t *testing.T) {
	req := noContentClient(t, http.StatusNoContent).NewCreditMemoPostRequest()
	resp, err := req.Do(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if resp.ID != "19993114" {
		t.Errorf("want the id from the Location header, got %q", resp.ID)
	}
}

func TestErrorWithoutBodyIsAnError(t *testing.T) {
	req := noContentClient(t, http.StatusInternalServerError).NewInvoicePostRequest()
	if _, err := req.Do(context.Background()); err == nil {
		t.Fatal("want an error for a 500 without a body")
	}
}

package netsuite

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// streamResetClient returns a client against an HTTP/2 server that resets the
// stream of the first request, as NetSuite resets the 101st request on a
// connection, and answers every later one. It counts the requests the server
// received and records their Authorization headers.
func streamResetClient(t *testing.T) (*Client, *atomic.Int32, *[]string) {
	t.Helper()
	var count atomic.Int32
	var auths []string
	var mu sync.Mutex
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		auths = append(auths, r.Header.Get("Authorization"))
		mu.Unlock()
		if count.Add(1) == 1 {
			// aborting the handler makes the server reset the stream
			panic(http.ErrAbortHandler)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"invoiceId":1,"attachmentCount":0,"attachments":[]}`))
	}))
	srv.EnableHTTP2 = true
	srv.Config.ErrorLog = nil
	srv.StartTLS()
	t.Cleanup(srv.Close)

	client := NewClient(srv.Client())
	client.SetUseTokenAuth(true)
	client.SetClientID("client")
	client.SetClientSecret("secret")
	client.SetTokenID("token")
	client.SetTokenSecret("token-secret")
	client.SetCompanyID("123")
	client.SetBaseURL(srv.URL + "/app/site/hosting/restlet.nl?script=1&deploy=1")
	return client, &count, &auths
}

func TestGetIsSentAgainAfterStreamReset(t *testing.T) {
	client, count, auths := streamResetClient(t)

	custom := client.NewCustomRequest()
	custom.SetMethod(http.MethodGet)
	req, err := client.NewRequest(context.Background(), &custom)
	if err != nil {
		t.Fatal(err)
	}

	body := struct {
		InvoiceID int `json:"invoiceId"`
	}{}
	resp, err := client.Do(req, &body)
	if err != nil {
		t.Fatalf("want the retry to succeed, got %v", err)
	}
	if resp.ProtoMajor != 2 {
		t.Fatalf("want HTTP/2, got %s", resp.Proto)
	}
	if body.InvoiceID != 1 {
		t.Errorf("want the body of the retry, got %+v", body)
	}
	if got := count.Load(); got != 2 {
		t.Errorf("want 2 requests, got %d", got)
	}

	// each attempt is signed on its own, with one Authorization header
	if len(*auths) != 2 || (*auths)[0] == (*auths)[1] {
		t.Errorf("want two differently signed attempts, got %q", *auths)
	}
	for _, a := range *auths {
		if strings.Count(a, "oauth_nonce") != 1 {
			t.Errorf("want one OAuth header per attempt, got %q", a)
		}
	}
}

func TestPostIsNotSentAgainAfterStreamReset(t *testing.T) {
	client, count, _ := streamResetClient(t)

	custom := client.NewCustomRequest()
	custom.SetMethod(http.MethodPost)
	req, err := client.NewRequest(context.Background(), &custom)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := client.Do(req, nil); err == nil {
		t.Fatal("want the stream reset as error for a POST")
	} else if !isStreamReset(err) {
		t.Errorf("want a stream reset error, got %v", err)
	}
	if got := count.Load(); got != 1 {
		t.Errorf("want 1 request, got %d", got)
	}
}

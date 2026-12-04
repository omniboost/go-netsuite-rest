package netsuite

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// suiteqlPagesClient returns a client against a SuiteQL endpoint that answers
// pages pages (of two rows each, ids by offset) and records the offsets and
// limits it was asked for
func suiteqlPagesClient(t *testing.T, pages int, requests *[]string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		*requests = append(*requests, fmt.Sprintf("offset=%d limit=%s", offset, r.URL.Query().Get("limit")))
		w.Header().Set("Content-Type", "application/json")
		hasMore := pages < 0 || offset/suiteqlPageSize < pages-1
		fmt.Fprintf(w, `{"items": [{"id": "%d"}, {"id": "%d"}], "hasMore": %t, "count": 2, "offset": %d}`,
			offset, offset+1, hasMore, offset)
	}))
	t.Cleanup(srv.Close)

	client := NewClient(nil)
	client.SetBaseURL(srv.URL)
	return client
}

func TestSuiteqlAllReturnsEveryPage(t *testing.T) {
	requests := []string{}
	client := suiteqlPagesClient(t, 3, &requests)
	req := client.NewSuiteqlPostRequest()
	req.RequestBody().Q = "SELECT id FROM customer ORDER BY id"
	resp, err := req.All(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"offset=0 limit=1000", "offset=1000 limit=1000", "offset=2000 limit=1000"}
	if strings.Join(requests, ", ") != strings.Join(want, ", ") {
		t.Errorf("want requests %v, got %v", want, requests)
	}
	customers, err := resp.ToCustomers(client)
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, c := range customers {
		ids = append(ids, c.ID)
	}
	if strings.Join(ids, ",") != "0,1,1000,1001,2000,2001" {
		t.Errorf("want the rows of every page, got %v", ids)
	}
	if resp.HasMore || resp.Count != 6 {
		t.Errorf("want hasMore false and count 6, got %t and %d", resp.HasMore, resp.Count)
	}
}

func TestSuiteqlAllNeedsOrderBy(t *testing.T) {
	requests := []string{}
	req := suiteqlPagesClient(t, 1, &requests).NewSuiteqlPostRequest()
	req.RequestBody().Q = "SELECT id FROM customer"
	if _, err := req.All(context.Background()); err == nil || !strings.Contains(err.Error(), "ORDER BY") {
		t.Fatalf("want an ORDER BY error, got %v", err)
	}
	if len(requests) != 0 {
		t.Errorf("want no request, got %v", requests)
	}
}

func TestSuiteqlAllFailsPastNetSuitesMaximum(t *testing.T) {
	requests := []string{}
	req := suiteqlPagesClient(t, -1, &requests).NewSuiteqlPostRequest()
	req.RequestBody().Q = "SELECT id FROM transactionline ORDER BY id"
	if _, err := req.All(context.Background()); err == nil || !strings.Contains(err.Error(), "more than 100000 rows") {
		t.Fatalf("want an error past 100000 rows, got %v", err)
	}
	if len(requests) != suiteqlMaxResults/suiteqlPageSize {
		t.Errorf("want %d requests, got %d", suiteqlMaxResults/suiteqlPageSize, len(requests))
	}
}

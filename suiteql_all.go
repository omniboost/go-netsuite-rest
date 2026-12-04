package netsuite

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
)

const (
	// rows per SuiteQL page: NetSuite's maximum
	suiteqlPageSize = 1000
	// NetSuite returns at most this many rows of a SuiteQL query through REST
	suiteqlMaxResults = 100000
)

var orderBy = regexp.MustCompile(`(?i)\border\s+by\b`)

// All runs the query page by page until NetSuite has no more rows and returns
// one response with the items of every page, so the To* conversions work on
// all of them. The query needs an ORDER BY on a unique column: without one
// NetSuite's pages can skip or repeat rows.
func (r *SuiteqlPostRequest) All(ctx context.Context) (SuiteqlPostResponseBody, error) {
	if !orderBy.MatchString(r.RequestBody().Q) {
		return *r.NewResponseBody(), fmt.Errorf("SuiteQL query without ORDER BY can't be paged reliably: %s", r.RequestBody().Q)
	}

	all := *r.NewResponseBody()
	items := []json.RawMessage{}
	r.QueryParams().Limit = suiteqlPageSize
	for offset := 0; ; offset += suiteqlPageSize {
		if offset >= suiteqlMaxResults {
			return *r.NewResponseBody(), fmt.Errorf("SuiteQL query has more than %d rows, NetSuite's maximum: %s", suiteqlMaxResults, r.RequestBody().Q)
		}

		r.QueryParams().Offset = offset
		page, err := r.Do(ctx)
		if err != nil {
			return page, err
		}

		pageItems := []json.RawMessage{}
		if len(page.Items) > 0 {
			if err := json.Unmarshal(page.Items, &pageItems); err != nil {
				return page, err
			}
		}
		items = append(items, pageItems...)

		if !page.HasMore {
			break
		}
	}

	b, err := json.Marshal(items)
	if err != nil {
		return *r.NewResponseBody(), err
	}
	all.Items = b
	all.Count = len(items)
	all.TotalResults = len(items)
	return all, nil
}

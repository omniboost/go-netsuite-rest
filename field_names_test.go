package netsuite

import (
	"encoding/json"
	"strings"
	"testing"
)

// class, department and account are sent with the REST record API's field
// names: the record API ignores "Class"/"Department", only the RESTlet
// lowercased them
func TestRecordsMarshalRESTFieldNames(t *testing.T) {
	refs := `"class": {"id": "4"}, "department": {"id": "12"}`
	for name, v := range map[string]struct {
		record any
		body   string
		want   []string
	}{
		"journal entry": {&JournalEntry{}, `{` + refs + `, "line": {"items": [{` + refs + `}]}}`,
			[]string{`"class":`, `"department":`}},
		"invoice": {&Invoice{}, `{` + refs + `}`, []string{`"class":`, `"department":`}},
		"statistical journal entry": {&StatisticalJournalEntry{},
			`{` + refs + `, "line": {"items": [{"account": {"id": "100"}, ` + refs + `}]}}`,
			[]string{`"class":`, `"department":`, `"account":`}},
	} {
		if err := json.Unmarshal([]byte(v.body), v.record); err != nil {
			t.Fatalf("%s: %s", name, err)
		}
		b, err := json.Marshal(v.record)
		if err != nil {
			t.Fatalf("%s: %s", name, err)
		}
		for _, want := range v.want {
			if !strings.Contains(string(b), want) {
				t.Errorf("%s: want %s in %s", name, want, b)
			}
		}
		for _, unwanted := range []string{`"Class"`, `"Department"`, `"Account"`} {
			if strings.Contains(string(b), unwanted) {
				t.Errorf("%s: want no %s in %s", name, unwanted, b)
			}
		}
	}
}

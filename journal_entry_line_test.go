package netsuite

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestJournalEntryLineSendsZeroDebitAndCredit(t *testing.T) {
	b, err := json.Marshal(JournalEntryLineElement{Memo: "nets to zero"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"debit":0`, `"credit":0`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("want %s in %s", want, b)
		}
	}
}

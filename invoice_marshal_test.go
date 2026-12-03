package netsuite

import (
	"encoding/json"
	"strings"
	"testing"
)

// an invoice line under legacy tax, as an integration posts it
func TestInvoiceMarshalsLegacyTaxLine(t *testing.T) {
	body := `{"externalId": "inv-1", "otherRefNum": "PO-1", "tranId": "1",
		"item": {"items": [{"item": {"id": "770"}, "amount": 100, "description": "Room",
			"department": {"id": "12"}, "location": {"id": "3"}, "taxCode": {"id": "573"}, "tax1Amt": 25,
			"custcol_x": "y"}]},
		"custbody_nch_source": {"id": "1"}}`
	invoice := Invoice{}
	if err := json.Unmarshal([]byte(body), &invoice); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(invoice)
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{`"externalId":"inv-1"`, `"otherRefNum":"PO-1"`, `"department":{"id":"12"}`,
		`"location":{"id":"3"}`, `"taxCode":{"id":"573"}`, `"tax1Amt":25`, `"custcol_x":"y"`, `"custbody_nch_source":{"id":"1"}`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("want %s in %s", want, b)
		}
	}
	// SuiteTax fields: empty under legacy tax, so left out
	for _, unwanted := range []string{`"taxAmount"`, `"taxDetailsReference"`, `"account"`} {
		if strings.Contains(string(b), unwanted) {
			t.Errorf("want no %s in %s", unwanted, b)
		}
	}
}

func TestCreditMemoMarshalsLegacyTaxLine(t *testing.T) {
	body := `{"externalId": "cm-1", "item": {"items": [{"item": {"id": "770"}, "amount": -100,
		"taxCode": {"id": "573"}, "tax1Amt": -25, "custcol_x": "y"}]}}`
	creditMemo := CreditMemo{}
	if err := json.Unmarshal([]byte(body), &creditMemo); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(creditMemo)
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{`"externalId":"cm-1"`, `"taxCode":{"id":"573"}`, `"tax1Amt":-25`, `"custcol_x":"y"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("want %s in %s", want, b)
		}
	}
}

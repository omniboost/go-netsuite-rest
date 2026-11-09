package netsuite_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	netsuite "github.com/omniboost/go-netsuite-rest"
)

func TestErrorResponse(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "rest api",
			body: `{"type":"https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.1","title":"Bad Request","status":400,"o:errorDetails":[{"detail":"Invalid value for account","o:errorCode":"INVALID_VALUE"}]}`,
			want: "INVALID_VALUE: Invalid value for account",
		},
		{
			name: "restlet suitescript 2.x",
			body: `{"error":{"code":"INVALID_FLD_VALUE","message":"{\"type\":\"error.SuiteScriptError\",\"name\":\"INVALID_FLD_VALUE\",\"message\":\"You have entered an Invalid Field Value 9999 for the following field: account\",\"stack\":[\"save(N/record)\"]}"}}`,
			want: "INVALID_FLD_VALUE: You have entered an Invalid Field Value 9999 for the following field: account",
		},
		{
			// as NetSuite sends it: the stack trace has raw newlines in the inner JSON
			name: "restlet suitescript 2.x with stack trace",
			body: `{"error":{"code":"JE_AMOUNTS_MUST_BALANCE","message":"{\"type\":\"error.SuiteScriptError\",\"name\":\"JE_AMOUNTS_MUST_BALANCE\",\"message\":\"The amounts in the journal entry must balance.\",\"id\":\"\",\"stack\":[\"Error\n    at RecordInvoker.save (suitescript/resources/javascript/record/serverRecordService.js:391:13)\"],\"notifyOff\":false,\"userFacing\":true}"}}`,
			want: "JE_AMOUNTS_MUST_BALANCE: The amounts in the journal entry must balance.",
		},
		{
			name: "restlet login",
			body: `{"error" : {"code" : "INVALID_LOGIN_ATTEMPT", "message" : "Invalid login attempt."}}`,
			want: "INVALID_LOGIN_ATTEMPT: Invalid login attempt.",
		},
		{
			name: "restlet plain message",
			body: `{"error":{"code":"SSS_REQUEST_LIMIT_EXCEEDED","message":"Request limit exceeded"}}`,
			want: "SSS_REQUEST_LIMIT_EXCEEDED: Request limit exceeded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				io.WriteString(w, tt.body)
			}))
			defer srv.Close()

			c := netsuite.NewClient(nil)
			c.SetBaseURL(srv.URL)
			c.SetDisallowUnknownFields(true)
			req := c.NewCustomRequest()
			req.SetMethod(http.MethodPost)

			_, err := req.Do(context.Background())
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %q, want %q", err.Error(), tt.want)
			}
		})
	}
}

package dice_deploy_services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCancelRequestSendsExpectedRequest(t *testing.T) {
	var gotMethod string
	var gotPath string
	var gotAuthorization string
	var gotRequest CancelReq

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuthorization = r.Header.Get(Authorization)
		if err := json.NewDecoder(r.Body).Decode(&gotRequest); err != nil {
			t.Errorf("failed to decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer server.Close()

	req := &CancelReq{RuntimeId: 42, Operator: "7"}
	conf := &Conf{
		DiceOpenapiPrefix: server.URL,
		DiceOpenapiToken:  "test-token",
	}

	if err := cancelRequest(req, "123", conf); err != nil {
		t.Fatalf("cancelRequest returned error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("unexpected HTTP method: %s", gotMethod)
	}
	if gotPath != "/api/deployments/123/actions/cancel" {
		t.Fatalf("unexpected request path: %s", gotPath)
	}
	if gotAuthorization != conf.DiceOpenapiToken {
		t.Fatalf("unexpected Authorization header: %q", gotAuthorization)
	}
	if gotRequest.RuntimeId != req.RuntimeId || gotRequest.Operator != req.Operator {
		t.Fatalf("unexpected request body: %+v", gotRequest)
	}
}

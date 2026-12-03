package elasticsearch_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	wies "github.com/wichat/wichat/backend/wi-shared/infra/elasticsearch"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
)

func TestClientPackage(t *testing.T) {
	t.Parallel()
}

func TestClientBulk(t *testing.T) {
	t.Parallel()

	var capturedBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/_bulk" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		capturedBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Elastic-Product", "Elasticsearch")
		_, _ = io.WriteString(w, `{"errors":true,"items":[{"index":{"_id":"m1","status":201}},{"delete":{"_id":"m2","status":404}}]}`)
	}))
	defer srv.Close()

	cli, err := wies.New(wies.Config{
		URL:   srv.URL,
		Index: "wichat-messages",
	}, logger.New(logger.Options{Service: "es-test", Env: "test", Level: "error"}))
	if err != nil {
		t.Fatalf("new es client: %v", err)
	}

	err = cli.Bulk(context.Background(), []wies.BulkOp{
		{
			Kind: wies.BulkOpIndexMessage,
			Message: &wies.MessageDoc{
				MessageID: "m1",
				GroupID:   "g1",
				ChannelID: "c1",
				Body:      "hello bulk",
			},
		},
		{
			Kind:      wies.BulkOpDeleteMessage,
			MessageID: "m2",
		},
	})
	if err != nil {
		t.Fatalf("bulk failed: %v", err)
	}

	if !strings.Contains(capturedBody, `"_id":"m1"`) || !strings.Contains(capturedBody, `"delete":{"_id":"m2","_index":"wichat-messages"}`) {
		t.Fatalf("unexpected bulk ndjson: %s", capturedBody)
	}
}

package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
)

const (
	DocKindMessage    = "message"
	DocKindAttachment = "attachment"
)

// MessageDoc is a message document for full-text search (v0 indexer).
type MessageDoc struct {
	DocKind           string `json:"doc_kind,omitempty"`
	MessageID         string `json:"message_id"`
	GroupID           string `json:"group_id"`
	ChannelID         string `json:"channel_id"`
	AuthorID          string `json:"author_id"`
	AuthorDisplayName string `json:"author_display_name"`
	Body              string `json:"body"`
	CreatedAt         string `json:"created_at"`
}

// AttachmentDoc indexes attachment filename metadata for group search.
type AttachmentDoc struct {
	DocKind      string `json:"doc_kind"`
	AttachmentID string `json:"attachment_id"`
	MessageID    string `json:"message_id,omitempty"`
	GroupID      string `json:"group_id"`
	ChannelID    string `json:"channel_id"`
	Filename     string `json:"filename"`
	ContentType  string `json:"content_type"`
	CreatedAt    string `json:"created_at"`
}

// Client indexes and queries chat messages.
//
// OpenSearch seam: this interface is the swap point for a future
// OpenSearch/Aiven backend. go-elasticsearch/v8 does a product check and
// rejects OpenSearch servers, so swapping backends is NOT a config change:
// it needs a new adapter implementing Client (e.g. on opensearch-go) plus a
// NewOpenSearch constructor. Config.Backend="opensearch" is rejected until
// that adapter exists; do not implement it by pointing this client at an
// OpenSearch URL.
type Client interface {
	EnsureIndex(ctx context.Context) error
	IndexMessage(ctx context.Context, doc MessageDoc) error
	IndexAttachment(ctx context.Context, doc AttachmentDoc) error
	DeleteMessage(ctx context.Context, messageID string) error
	Bulk(ctx context.Context, ops []BulkOp) error
	SearchMessages(ctx context.Context, groupID, query string, channelIDs []string, limit int) ([]MessageDoc, error)
	SearchAttachments(ctx context.Context, groupID, query string, channelIDs []string, limit int, imagesOnly bool) ([]AttachmentDoc, error)
}

// BulkOpKind selects the operation in a Bulk request.
type BulkOpKind string

const (
	BulkOpIndexMessage    BulkOpKind = "index_message"
	BulkOpIndexAttachment BulkOpKind = "index_attachment"
	BulkOpDeleteMessage   BulkOpKind = "delete_message"
)

// BulkOp is one item in a batched Elasticsearch _bulk request.
type BulkOp struct {
	Kind       BulkOpKind
	Message    *MessageDoc
	Attachment *AttachmentDoc
	MessageID  string
}

type esClient struct {
	es    *elasticsearch.Client
	index string
	log   logger.Logger
}

// New returns a Client. Empty URL yields nil (no error).
// Backend/auth misconfiguration (opensearch backend, unpaired credentials,
// unreadable CA file) fails fast, before the empty-URL check.
func New(cfg Config, log logger.Logger) (Client, error) {
	if err := cfg.validateBasic(); err != nil {
		return nil, err
	}
	url := strings.TrimSpace(cfg.URL)
	if url == "" {
		return nil, nil
	}
	index := strings.TrimSpace(cfg.Index)
	if index == "" {
		return nil, fmt.Errorf("elasticsearch: index required when url is set")
	}

	transport, err := cfg.transport()
	if err != nil {
		return nil, err
	}
	esCfg := elasticsearch.Config{
		Addresses: []string{url},
		Username:  strings.TrimSpace(cfg.Username),
		Password:  cfg.Password,
	}
	if transport != nil {
		esCfg.Transport = transport
	}
	es, err := elasticsearch.NewClient(esCfg)
	if err != nil {
		return nil, fmt.Errorf("elasticsearch client: %w", err)
	}

	return esClient{es: es, index: index, log: log}, nil
}

func (c esClient) EnsureIndex(ctx context.Context) error {
	res, err := c.es.Indices.Exists([]string{c.index}, c.es.Indices.Exists.WithContext(ctx))
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode == 200 {
		return nil
	}

	mapping := map[string]any{
		"mappings": map[string]any{
			"properties": map[string]any{
				"doc_kind":            map[string]string{"type": "keyword"},
				"message_id":          map[string]string{"type": "keyword"},
				"attachment_id":       map[string]string{"type": "keyword"},
				"group_id":            map[string]string{"type": "keyword"},
				"channel_id":          map[string]string{"type": "keyword"},
				"filename":            map[string]string{"type": "text"},
				"content_type":        map[string]string{"type": "keyword"},
				"author_id":           map[string]string{"type": "keyword"},
				"author_display_name": map[string]string{"type": "text"},
				"body":                map[string]string{"type": "text"},
				"created_at":          map[string]string{"type": "date"},
			},
		},
	}
	body, err := json.Marshal(mapping)
	if err != nil {
		return err
	}

	createRes, err := c.es.Indices.Create(
		c.index,
		c.es.Indices.Create.WithContext(ctx),
		c.es.Indices.Create.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return err
	}
	defer func() { _ = createRes.Body.Close() }()

	if createRes.IsError() {
		return readAPIError("create index", createRes)
	}

	return nil
}

func (c esClient) IndexMessage(ctx context.Context, doc MessageDoc) error {
	if strings.TrimSpace(doc.DocKind) == "" {
		doc.DocKind = DocKindMessage
	}
	payload, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	res, err := c.es.Index(
		c.index,
		bytes.NewReader(payload),
		c.es.Index.WithContext(ctx),
		c.es.Index.WithDocumentID(doc.MessageID),
		c.es.Index.WithRefresh("false"),
	)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()

	if res.IsError() {
		return readAPIError("index message", res)
	}

	return nil
}

func (c esClient) IndexAttachment(ctx context.Context, doc AttachmentDoc) error {
	doc.DocKind = DocKindAttachment
	payload, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	docID := strings.TrimSpace(doc.AttachmentID)
	if docID == "" {
		return fmt.Errorf("elasticsearch: empty attachment id")
	}

	res, err := c.es.Index(
		c.index,
		bytes.NewReader(payload),
		c.es.Index.WithContext(ctx),
		c.es.Index.WithDocumentID("att:"+docID),
		c.es.Index.WithRefresh("false"),
	)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.IsError() {
		return readAPIError("index attachment", res)
	}
	return nil
}

func (c esClient) Bulk(ctx context.Context, ops []BulkOp) error {
	if len(ops) == 0 {
		return nil
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	hasOps := false

	for _, op := range ops {
		switch op.Kind {
		case BulkOpIndexMessage:
			if op.Message == nil {
				continue
			}
			doc := *op.Message
			id := strings.TrimSpace(doc.MessageID)
			if id == "" {
				return fmt.Errorf("elasticsearch: empty message id in bulk")
			}
			if strings.TrimSpace(doc.DocKind) == "" {
				doc.DocKind = DocKindMessage
			}
			if err := enc.Encode(map[string]any{
				"index": map[string]string{"_index": c.index, "_id": id},
			}); err != nil {
				return err
			}
			if err := enc.Encode(doc); err != nil {
				return err
			}
			hasOps = true
		case BulkOpIndexAttachment:
			if op.Attachment == nil {
				continue
			}
			doc := *op.Attachment
			id := strings.TrimSpace(doc.AttachmentID)
			if id == "" {
				return fmt.Errorf("elasticsearch: empty attachment id in bulk")
			}
			doc.DocKind = DocKindAttachment
			if err := enc.Encode(map[string]any{
				"index": map[string]string{"_index": c.index, "_id": "att:" + id},
			}); err != nil {
				return err
			}
			if err := enc.Encode(doc); err != nil {
				return err
			}
			hasOps = true
		case BulkOpDeleteMessage:
			id := strings.TrimSpace(op.MessageID)
			if id == "" {
				return fmt.Errorf("elasticsearch: empty message id in bulk delete")
			}
			if err := enc.Encode(map[string]any{
				"delete": map[string]string{"_index": c.index, "_id": id},
			}); err != nil {
				return err
			}
			hasOps = true
		}
	}

	if !hasOps {
		return nil
	}

	res, err := c.es.Bulk(
		bytes.NewReader(buf.Bytes()),
		c.es.Bulk.WithContext(ctx),
		c.es.Bulk.WithRefresh("false"),
	)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()

	if res.IsError() {
		return readAPIError("bulk", res)
	}

	var bulkRes struct {
		Errors bool `json:"errors"`
		Items  []map[string]struct {
			Status int `json:"status"`
			Error  any `json:"error"`
		} `json:"items"`
	}
	if err := json.NewDecoder(res.Body).Decode(&bulkRes); err != nil {
		return fmt.Errorf("elasticsearch bulk decode: %w", err)
	}
	if !bulkRes.Errors {
		return nil
	}

	for _, item := range bulkRes.Items {
		for action, detail := range item {
			if action == "delete" && detail.Status == 404 {
				continue
			}
			if detail.Error != nil || detail.Status >= 400 {
				return fmt.Errorf("elasticsearch bulk %s failed (status %d): %v", action, detail.Status, detail.Error)
			}
		}
	}

	return nil
}

func (c esClient) DeleteMessage(ctx context.Context, messageID string) error {
	messageID = strings.TrimSpace(messageID)
	if messageID == "" {
		return fmt.Errorf("elasticsearch: empty message id")
	}

	res, err := c.es.Delete(
		c.index,
		messageID,
		c.es.Delete.WithContext(ctx),
		c.es.Delete.WithRefresh("false"),
	)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != 404 && res.IsError() {
		return readAPIError("delete message", res)
	}

	// Remove attachment documents tied to the deleted message as well.
	delQuery, err := json.Marshal(map[string]any{
		"query": map[string]any{
			"bool": map[string]any{
				"filter": []any{
					map[string]any{"term": map[string]any{"doc_kind": DocKindAttachment}},
					map[string]any{"term": map[string]any{"message_id": messageID}},
				},
			},
		},
	})
	if err != nil {
		return err
	}
	dbqRes, err := c.es.DeleteByQuery(
		[]string{c.index},
		bytes.NewReader(delQuery),
		c.es.DeleteByQuery.WithContext(ctx),
		c.es.DeleteByQuery.WithConflicts("proceed"),
	)
	if err != nil {
		return err
	}
	defer func() { _ = dbqRes.Body.Close() }()
	if dbqRes.StatusCode != 404 && dbqRes.IsError() {
		return readAPIError("delete message attachments", dbqRes)
	}

	return nil
}

func (c esClient) SearchMessages(ctx context.Context, groupID, query string, channelIDs []string, limit int) ([]MessageDoc, error) {
	groupID = strings.TrimSpace(groupID)
	query = strings.TrimSpace(query)
	if groupID == "" || query == "" || len(channelIDs) == 0 {
		return nil, nil
	}
	if limit <= 0 {
		limit = 8
	}
	if limit > 50 {
		limit = 50
	}

	payload := map[string]any{
		"size": limit,
		"sort": []any{map[string]any{"created_at": map[string]string{"order": "desc"}}},
		"query": map[string]any{
			"bool": map[string]any{
				"filter": []any{
					map[string]any{"term": map[string]any{"group_id": groupID}},
					map[string]any{"terms": map[string]any{"channel_id": channelIDs}},
					map[string]any{
						"bool": map[string]any{
							"should": []any{
								map[string]any{"term": map[string]any{"doc_kind": DocKindMessage}},
								map[string]any{"bool": map[string]any{"must_not": map[string]any{"exists": map[string]string{"field": "doc_kind"}}}},
							},
							"minimum_should_match": 1,
						},
					},
				},
				"must": []any{
					map[string]any{
						"match": map[string]any{
							"body": map[string]any{
								"query":    query,
								"operator": "and",
							},
						},
					},
				},
			},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	res, err := c.es.Search(
		c.es.Search.WithContext(ctx),
		c.es.Search.WithIndex(c.index),
		c.es.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.IsError() {
		return nil, readAPIError("search messages", res)
	}

	var parsed struct {
		Hits struct {
			Hits []struct {
				Source MessageDoc `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return nil, err
	}

	out := make([]MessageDoc, 0, len(parsed.Hits.Hits))
	for _, hit := range parsed.Hits.Hits {
		if hit.Source.MessageID == "" {
			continue
		}
		out = append(out, hit.Source)
	}
	return out, nil
}

func (c esClient) SearchAttachments(ctx context.Context, groupID, query string, channelIDs []string, limit int, imagesOnly bool) ([]AttachmentDoc, error) {
	groupID = strings.TrimSpace(groupID)
	query = strings.TrimSpace(query)
	if groupID == "" || query == "" || len(channelIDs) == 0 {
		return nil, nil
	}
	if limit <= 0 {
		limit = 8
	}
	if limit > 50 {
		limit = 50
	}

	filters := []any{
		map[string]any{"term": map[string]any{"group_id": groupID}},
		map[string]any{"terms": map[string]any{"channel_id": channelIDs}},
		map[string]any{"term": map[string]any{"doc_kind": DocKindAttachment}},
	}
	if imagesOnly {
		filters = append(filters, map[string]any{"prefix": map[string]any{"content_type": "image/"}})
	}

	payload := map[string]any{
		"size": limit,
		"sort": []any{map[string]any{"created_at": map[string]string{"order": "desc"}}},
		"query": map[string]any{
			"bool": map[string]any{
				"filter": filters,
				"must": []any{
					map[string]any{
						"match": map[string]any{
							"filename": map[string]any{
								"query":    query,
								"operator": "and",
							},
						},
					},
				},
			},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	res, err := c.es.Search(
		c.es.Search.WithContext(ctx),
		c.es.Search.WithIndex(c.index),
		c.es.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.IsError() {
		return nil, readAPIError("search attachments", res)
	}

	var parsed struct {
		Hits struct {
			Hits []struct {
				Source AttachmentDoc `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return nil, err
	}

	out := make([]AttachmentDoc, 0, len(parsed.Hits.Hits))
	for _, hit := range parsed.Hits.Hits {
		if hit.Source.AttachmentID == "" {
			continue
		}
		out = append(out, hit.Source)
	}
	return out, nil
}

func readAPIError(label string, res *esapi.Response) error {
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, res.Body)
	return fmt.Errorf("elasticsearch %s: %s %s", label, res.Status(), strings.TrimSpace(buf.String()))
}

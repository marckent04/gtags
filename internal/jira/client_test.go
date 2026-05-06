package jira

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-resty/resty/v2"
)

type searchRequestPayload struct {
	JQL        string   `json:"jql"`
	Fields     []string `json:"fields"`
	MaxResults int      `json:"maxResults"`
	StartAt    int      `json:"startAt"`
}

func TestFetchTicketInfos_BulkPayloadAndDedupe(t *testing.T) {
	requestCount := 0
	var captured searchRequestPayload

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/3/search" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}

		requestCount++
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode request body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"total": 2,
			"issues": [
				{"key":"PROJ-1","fields":{"summary":"A","status":{"name":"Done"}}},
				{"key":"PROJ-2","fields":{"summary":"B","status":{"name":"In Progress"}}}
			]
		}`))
	}))
	defer ts.Close()

	c := &Client{rest: resty.New().SetBaseURL(ts.URL)}
	infos := c.FetchTicketInfos([]string{"proj-1", "PROJ-2", " PROJ-1 "})

	if requestCount != 1 {
		t.Fatalf("expected 1 request, got %d", requestCount)
	}
	if captured.MaxResults != 2 {
		t.Fatalf("expected maxResults=2, got %d", captured.MaxResults)
	}
	if captured.StartAt != 0 {
		t.Fatalf("expected startAt=0, got %d", captured.StartAt)
	}
	if len(captured.Fields) != 2 || captured.Fields[0] != "summary" || captured.Fields[1] != "status" {
		t.Fatalf("unexpected fields payload: %#v", captured.Fields)
	}
	if !strings.Contains(captured.JQL, `"PROJ-1"`) || !strings.Contains(captured.JQL, `"PROJ-2"`) {
		t.Fatalf("expected quoted keys in JQL, got %q", captured.JQL)
	}

	if got := infos["PROJ-1"].Status; got != "Done" {
		t.Fatalf("expected PROJ-1 status Done, got %q", got)
	}
	if got := infos["PROJ-2"].Title; got != "B" {
		t.Fatalf("expected PROJ-2 title B, got %q", got)
	}
}

func TestFetchTicketInfos_BatchFailureFallbackAndContinue(t *testing.T) {
	requestCount := 0
	issueRequestCount := 0

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/rest/api/3/issue/") {
			issueRequestCount++
			key := strings.TrimPrefix(r.URL.Path, "/rest/api/3/issue/")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(fmt.Sprintf(`{
				"fields": {
					"summary": "Fallback %s",
					"status": {"name": "Done"}
				}
			}`, key)))
			return
		}

		requestCount++

		var req searchRequestPayload
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request body: %v", err)
		}

		if requestCount == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"temporary"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"total": 1,
			"issues": [
				{"key":"PROJ-51","fields":{"summary":"Recovered","status":{"name":"Done"}}}
			]
		}`))
	}))
	defer ts.Close()

	keys := make([]string, 0, 51)
	for i := 1; i <= 51; i++ {
		keys = append(keys, fmt.Sprintf("PROJ-%d", i))
	}

	c := &Client{rest: resty.New().SetBaseURL(ts.URL)}
	infos := c.FetchTicketInfos(keys)

	if requestCount != 2 {
		t.Fatalf("expected 2 batch requests, got %d", requestCount)
	}
	if issueRequestCount != 50 {
		t.Fatalf("expected 50 fallback issue requests, got %d", issueRequestCount)
	}

	for i := 1; i <= 50; i++ {
		key := fmt.Sprintf("PROJ-%d", i)
		if got := infos[key].Status; got != "Done" {
			t.Fatalf("expected %s status %q, got %q", key, "Done", got)
		}
	}

	if got := infos["PROJ-51"].Status; got != "Done" {
		t.Fatalf("expected PROJ-51 status Done, got %q", got)
	}
}

func TestFetchTicketInfos_MissingIssueAndEmptyStatusFallback(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/rest/api/3/issue/") {
			key := strings.TrimPrefix(r.URL.Path, "/rest/api/3/issue/")
			if key == "PROJ-1" {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{
					"fields": {
						"summary": "First",
						"status": {"name": ""}
					}
				}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"fields": {
					"summary": "Second",
					"status": {"name": "To Do"}
				}
			}`))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"total": 2,
			"issues": [
				{"key":"PROJ-1","fields":{"summary":"First","status":{"name":""}}}
			]
		}`))
	}))
	defer ts.Close()

	c := &Client{rest: resty.New().SetBaseURL(ts.URL)}
	infos := c.FetchTicketInfos([]string{"PROJ-1", "PROJ-2"})

	if got := infos["PROJ-1"].Status; got != UnknownStatus {
		t.Fatalf("expected PROJ-1 empty status fallback to %q, got %q", UnknownStatus, got)
	}
	if got := infos["PROJ-2"].Status; got != "To Do" {
		t.Fatalf("expected PROJ-2 fallback single fetch status %q, got %q", "To Do", got)
	}
}

func TestFetchTicketInfos_PaginatesWithinBatch(t *testing.T) {
	requestCount := 0
	startAts := make([]int, 0, 2)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		var req searchRequestPayload
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		startAts = append(startAts, req.StartAt)

		w.Header().Set("Content-Type", "application/json")
		if req.StartAt == 0 {
			_, _ = w.Write([]byte(`{
				"total": 3,
				"issues": [
					{"key":"PROJ-1","fields":{"summary":"One","status":{"name":"To Do"}}},
					{"key":"PROJ-2","fields":{"summary":"Two","status":{"name":"In Progress"}}}
				]
			}`))
			return
		}

		_, _ = w.Write([]byte(`{
			"total": 3,
			"issues": [
				{"key":"PROJ-3","fields":{"summary":"Three","status":{"name":"Done"}}}
			]
		}`))
	}))
	defer ts.Close()

	c := &Client{rest: resty.New().SetBaseURL(ts.URL)}
	infos := c.FetchTicketInfos([]string{"PROJ-1", "PROJ-2", "PROJ-3"})

	if requestCount != 2 {
		t.Fatalf("expected 2 paged requests, got %d", requestCount)
	}
	if len(startAts) != 2 || startAts[0] != 0 || startAts[1] != 2 {
		t.Fatalf("unexpected startAt progression: %#v", startAts)
	}

	if infos["PROJ-1"].Status != "To Do" || infos["PROJ-2"].Status != "In Progress" || infos["PROJ-3"].Status != "Done" {
		t.Fatalf("unexpected statuses: %#v", infos)
	}
}

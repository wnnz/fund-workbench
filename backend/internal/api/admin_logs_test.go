package api

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestParseAdminLogFilter(t *testing.T) {
	request := httptest.NewRequest("GET", "/api/admin/logs?query=%E5%9F%BA%E9%87%91&userId=11111111-1111-4111-8111-111111111111&eventType=ai_user_message&status=complete&from=2026-08-01T00%3A00%3A00Z&to=2026-08-06T12%3A00%3A00Z&page=2&pageSize=50", nil)
	filter, err := parseAdminLogFilter(request)
	if err != nil {
		t.Fatal(err)
	}
	if filter.Query != "基金" || filter.EventType != "ai_user_message" || filter.Status != "complete" || filter.Page != 2 || filter.PageSize != 50 {
		t.Fatalf("unexpected filter: %+v", filter)
	}
	if filter.From == nil || filter.To == nil || !filter.From.Equal(time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected time range: %+v", filter)
	}
}

func TestParseAdminLogFilterRejectsInvalidValues(t *testing.T) {
	for _, path := range []string{
		"/api/admin/logs?userId=not-a-uuid",
		"/api/admin/logs?eventType=secret",
		"/api/admin/logs?status=unknown",
		"/api/admin/logs?from=2026-08-07T00%3A00%3A00Z&to=2026-08-06T00%3A00%3A00Z",
	} {
		if _, err := parseAdminLogFilter(httptest.NewRequest("GET", path, nil)); err == nil {
			t.Fatalf("expected invalid filter for %s", path)
		}
	}
}

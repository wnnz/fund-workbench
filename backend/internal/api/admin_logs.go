package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"fundanalysis/backend/internal/store"
	"github.com/google/uuid"
)

var adminLogEventTypes = map[string]bool{
	"auth": true, "user": true, "ai_user_message": true, "ai_assistant_message": true,
	"ai_admin": true, "system": true, "sync_job": true, "audit": true,
}

var adminLogStatuses = map[string]bool{
	"success": true, "failed": true, "complete": true, "streaming": true,
	"cancelled": true, "error": true, "queued": true, "running": true, "completed": true,
}

func (s *Server) listAdminLogs(w http.ResponseWriter, r *http.Request) {
	filter, err := parseAdminLogFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_log_filter", err.Error())
		return
	}
	page, err := s.store.ListAdminLogs(r.Context(), filter)
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page, nil)
}

func parseAdminLogFilter(r *http.Request) (store.AdminLogFilter, error) {
	values := r.URL.Query()
	filter := store.AdminLogFilter{
		Query: strings.TrimSpace(values.Get("query")), UserID: strings.TrimSpace(values.Get("userId")),
		EventType: strings.TrimSpace(values.Get("eventType")), Status: strings.TrimSpace(values.Get("status")),
		Page: queryPositiveInt(values.Get("page"), 1), PageSize: queryPositiveInt(values.Get("pageSize"), 30),
	}
	if len([]rune(filter.Query)) > 200 {
		return filter, fmt.Errorf("关键词不能超过200个字符")
	}
	if filter.UserID != "" {
		if _, err := uuid.Parse(filter.UserID); err != nil {
			return filter, fmt.Errorf("用户筛选参数无效")
		}
	}
	if filter.EventType != "" && !adminLogEventTypes[filter.EventType] {
		return filter, fmt.Errorf("日志类型筛选参数无效")
	}
	if filter.Status != "" && !adminLogStatuses[filter.Status] {
		return filter, fmt.Errorf("结果筛选参数无效")
	}
	var err error
	if filter.From, err = parseAdminLogTime(values.Get("from")); err != nil {
		return filter, fmt.Errorf("开始时间无效")
	}
	if filter.To, err = parseAdminLogTime(values.Get("to")); err != nil {
		return filter, fmt.Errorf("结束时间无效")
	}
	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		return filter, fmt.Errorf("开始时间不能晚于结束时间")
	}
	return filter, nil
}

func parseAdminLogTime(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func queryPositiveInt(value string, fallback int) int {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return fallback
	}
	return parsed
}

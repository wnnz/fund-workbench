package api

import (
	"net/http"

	"fundanalysis/backend/internal/domain"
	"fundanalysis/backend/internal/store"
	"github.com/go-chi/chi/v5"
)

func (s *Server) watchlist(w http.ResponseWriter, r *http.Request) {
	page, err := s.store.SearchFunds(r.Context(), currentUser(r).ID, store.FundFilter{WatchlistOnly: true, Page: 1, PageSize: 100})
	if err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, page, &meta{Source: "user", Coverage: "watchlist"})
}
func (s *Server) setWatchlist(w http.ResponseWriter, r *http.Request) {
	var input struct {
		AlipayConfirmed bool     `json:"alipayConfirmed"`
		Note            string   `json:"note"`
		GroupName       string   `json:"groupName"`
		Tags            []string `json:"tags"`
		Rating          *int     `json:"rating"`
		ResearchStatus  string   `json:"researchStatus"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, 400, "invalid_request", "自选参数无效")
		return
	}
	id, err := s.store.FundIDByCode(r.Context(), chi.URLParam(r, "code"))
	if err != nil {
		mapStoreError(w, err)
		return
	}
	meta := domain.WatchlistMetadata{Note: input.Note, GroupName: input.GroupName, Tags: input.Tags, Rating: input.Rating, ResearchStatus: input.ResearchStatus}
	if err = s.store.UpdateWatchlist(r.Context(), currentUser(r).ID, id, input.AlipayConfirmed, meta); err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"saved": true}, nil)
}
func (s *Server) removeWatchlist(w http.ResponseWriter, r *http.Request) {
	id, err := s.store.FundIDByCode(r.Context(), chi.URLParam(r, "code"))
	if err != nil {
		mapStoreError(w, err)
		return
	}
	if err = s.store.RemoveWatchlist(r.Context(), currentUser(r).ID, id); err != nil {
		mapStoreError(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"removed": true}, nil)
}

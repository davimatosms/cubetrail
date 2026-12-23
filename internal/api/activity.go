package api

import (
	"cmp"
	"encoding/base64"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/models"
)

const (
	defaultActivityPage = 50
	maxActivityPage     = 200
)

type activityResponse struct {
	ID       string              `json:"id"`
	Kind     domain.ActivityKind `json:"kind"`
	AgentID  string              `json:"agent_id"`
	ThreadID string              `json:"thread_id"`
	Text     string              `json:"text"`
	Status   string              `json:"status"`
	At       time.Time           `json:"at"`
}

type usageResponse struct {
	TokensIn     int `json:"tokens_in"`
	TokensOut    int `json:"tokens_out"`
	CachedTokens int `json:"cached_tokens"` // Part of tokens_in.
	Total        int `json:"total"`
}

func newUsageResponse(usage domain.Usage) usageResponse {
	return usageResponse{TokensIn: usage.TokensIn, TokensOut: usage.TokensOut, CachedTokens: usage.CachedTokens, Total: usage.Total()}
}

type agentUsageResponse struct {
	AgentID string `json:"agent_id"`
	usageResponse
}

// modelUsageResponse says where the tokens were spent.
type modelUsageResponse struct {
	Origin   models.Origin `json:"origin"`
	Provider string        `json:"provider"`
	Model    string        `json:"model"`
	usageResponse
}

func (s *Server) registerActivityRoutes() {
	s.handle("GET /api/activity", s.listActivity)
	s.handle("GET /api/usage", s.getUsage)
}

// listActivity returns one page, newest first. next_cursor goes in "cursor" to read the
// next one, and is empty at the end.
func (s *Server) listActivity(w http.ResponseWriter, r *http.Request) error {
	period, err := queryPeriod(r)
	if err != nil {
		return err
	}
	limit, err := queryNumber(r, "limit", defaultActivityPage)
	if err != nil {
		return err
	}
	if limit < 1 || limit > maxActivityPage {
		return badRequest("limit vai de 1 a 200")
	}
	before, err := decodeCursor(r.URL.Query().Get("cursor"))
	if err != nil {
		return err
	}
	// One more than asked tells whether there is another page.
	entries, err := s.store.Activity(r.Context(), memory.ActivityFilter{AgentID: r.URL.Query().Get("agent_id"), Period: period, Before: before, Limit: int(limit) + 1})
	if err != nil {
		return err
	}
	cursor := ""
	if len(entries) > int(limit) {
		entries = entries[:limit]
		cursor = encodeCursor(entries[limit-1])
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"activity":    mapSlice(entries, func(entry domain.Activity) activityResponse { return activityResponse(entry) }),
		"next_cursor": cursor,
	})
	return nil
}

func (s *Server) getUsage(w http.ResponseWriter, r *http.Request) error {
	period, err := queryPeriod(r)
	if err != nil {
		return err
	}
	spent, err := s.store.Usage(r.Context(), period, r.URL.Query().Get("agent_id"))
	if err != nil {
		return err
	}
	type place struct{ provider, model string }
	var total domain.Usage
	byAgent, byModel, byOrigin := map[string]domain.Usage{}, map[place]domain.Usage{}, map[models.Origin]domain.Usage{}
	for _, item := range spent {
		where, origin := place{item.Provider, item.Model}, models.OriginOf(item.Provider)
		total = total.Add(item.Usage)
		byAgent[item.AgentID] = byAgent[item.AgentID].Add(item.Usage)
		byModel[where] = byModel[where].Add(item.Usage)
		byOrigin[origin] = byOrigin[origin].Add(item.Usage)
	}
	agents := []agentUsageResponse{}
	for id, usage := range byAgent {
		agents = append(agents, agentUsageResponse{id, newUsageResponse(usage)})
	}
	slices.SortFunc(agents, func(a, b agentUsageResponse) int {
		return cmp.Or(cmp.Compare(b.Total, a.Total), strings.Compare(a.AgentID, b.AgentID))
	})
	places := []modelUsageResponse{}
	for where, usage := range byModel {
		places = append(places, modelUsageResponse{models.OriginOf(where.provider), where.provider, where.model, newUsageResponse(usage)})
	}
	slices.SortFunc(places, func(a, b modelUsageResponse) int {
		return cmp.Or(cmp.Compare(b.Total, a.Total), strings.Compare(a.Provider, b.Provider), strings.Compare(a.Model, b.Model))
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"total": newUsageResponse(total), "agents": agents, "models": places,
		"origins": map[models.Origin]usageResponse{
			models.OriginLocal: newUsageResponse(byOrigin[models.OriginLocal]),
			models.OriginPlan:  newUsageResponse(byOrigin[models.OriginPlan]),
			models.OriginKey:   newUsageResponse(byOrigin[models.OriginKey]),
		},
	})
	return nil
}

// queryPeriod reads "since" and "until". The client chooses them, because only it knows
// when the day of the user begins.
func queryPeriod(r *http.Request) (period domain.Period, err error) {
	for name, target := range map[string]*time.Time{"since": &period.Since, "until": &period.Until} {
		value := r.URL.Query().Get(name)
		if value == "" {
			continue
		}
		if *target, err = time.Parse(time.RFC3339, value); err != nil {
			return period, badRequest(name + " precisa ser uma data como 2026-12-23T00:00:00-03:00")
		}
	}
	return period, nil
}

func encodeCursor(entry domain.Activity) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(entry.At.UnixMilli(), 10) + " " + entry.ID))
}

func decodeCursor(cursor string) (*domain.Activity, error) {
	if cursor == "" {
		return nil, nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(cursor)
	at, id, found := strings.Cut(string(decoded), " ")
	moment, numberErr := strconv.ParseInt(at, 10, 64)
	if err != nil || numberErr != nil || !found {
		return nil, badRequest("cursor inválido")
	}
	return &domain.Activity{ID: id, At: time.UnixMilli(moment)}, nil
}

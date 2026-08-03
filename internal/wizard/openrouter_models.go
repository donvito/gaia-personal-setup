package wizard

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// OpenRouter model catalog (cached) for the custom-model search UI.

type orModel struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	ContextLength int     `json:"contextLength,omitempty"`
	PromptPerM    float64 `json:"promptPerM,omitempty"`    // USD per 1M input tokens
	CompletionPerM float64 `json:"completionPerM,omitempty"` // USD per 1M output tokens
	URL           string  `json:"url"`
}

type orCache struct {
	mu        sync.Mutex
	fetchedAt time.Time
	models    []orModel
	err       string
}

var openRouterCache orCache

const openRouterModelsURL = "https://openrouter.ai/api/v1/models"
const openRouterCacheTTL = 6 * time.Hour

func (s *Server) handleOpenRouterModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	limit := 25
	if v := r.URL.Query().Get("limit"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}

	models, err := getOpenRouterModels()
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}

	results := filterOpenRouterModels(models, q, limit)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"query":   q,
		"count":   len(results),
		"total":   len(models),
		"models":  results,
		"source":  "openrouter",
		"cached":  true,
	})
}

func getOpenRouterModels() ([]orModel, error) {
	openRouterCache.mu.Lock()
	defer openRouterCache.mu.Unlock()

	if len(openRouterCache.models) > 0 && time.Since(openRouterCache.fetchedAt) < openRouterCacheTTL {
		return openRouterCache.models, nil
	}

	client := &http.Client{Timeout: 25 * time.Second}
	req, err := http.NewRequest(http.MethodGet, openRouterModelsURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "gaia-setup-personal/0.2 (donvitocodes.com)")

	res, err := client.Do(req)
	if err != nil {
		if len(openRouterCache.models) > 0 {
			return openRouterCache.models, nil // stale ok
		}
		return nil, fmt.Errorf("could not reach OpenRouter model list: %w", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		if len(openRouterCache.models) > 0 {
			return openRouterCache.models, nil
		}
		return nil, fmt.Errorf("OpenRouter models HTTP %d", res.StatusCode)
	}

	var raw struct {
		Data []struct {
			ID            string `json:"id"`
			Name          string `json:"name"`
			ContextLength int    `json:"context_length"`
			Pricing       struct {
				Prompt     string `json:"prompt"`
				Completion string `json:"completion"`
			} `json:"pricing"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse OpenRouter models: %w", err)
	}

	out := make([]orModel, 0, len(raw.Data))
	for _, m := range raw.Data {
		id := strings.TrimSpace(m.ID)
		if id == "" || strings.HasPrefix(id, "~") {
			// skip aliases like ~deepseek/...-latest
			continue
		}
		out = append(out, orModel{
			ID:             id,
			Name:           strings.TrimSpace(m.Name),
			ContextLength:  m.ContextLength,
			PromptPerM:     perMillion(m.Pricing.Prompt),
			CompletionPerM: perMillion(m.Pricing.Completion),
			URL:            "https://openrouter.ai/" + id,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	openRouterCache.models = out
	openRouterCache.fetchedAt = time.Now()
	openRouterCache.err = ""
	return out, nil
}

func perMillion(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	var v float64
	if _, err := fmt.Sscanf(s, "%f", &v); err != nil {
		return 0
	}
	return v * 1_000_000
}

func filterOpenRouterModels(all []orModel, q string, limit int) []orModel {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		// popular-ish prefix when empty: return a short starter set
		prefer := []string{
			"deepseek/deepseek-v4-flash-0731",
			"qwen/qwen3.6-35b-a3b",
			"z-ai/glm-5.2",
			"openai/gpt-5.6-luna",
			"x-ai/grok-4.5",
		}
		byID := map[string]orModel{}
		for _, m := range all {
			byID[m.ID] = m
		}
		out := make([]orModel, 0, limit)
		for _, id := range prefer {
			if m, ok := byID[id]; ok {
				out = append(out, m)
			}
		}
		// fill with first models
		for _, m := range all {
			if len(out) >= limit {
				break
			}
			dup := false
			for _, x := range out {
				if x.ID == m.ID {
					dup = true
					break
				}
			}
			if !dup {
				out = append(out, m)
			}
		}
		return out
	}

	type scored struct {
		m orModel
		s int
	}
	var hits []scored
	parts := strings.Fields(q)
	for _, m := range all {
		id := strings.ToLower(m.ID)
		name := strings.ToLower(m.Name)
		score := 0
		ok := true
		for _, p := range parts {
			if strings.Contains(id, p) {
				score += 3
				if strings.HasPrefix(id, p) || strings.Contains(id, "/"+p) {
					score += 2
				}
			} else if strings.Contains(name, p) {
				score += 1
			} else {
				ok = false
				break
			}
		}
		if ok && score > 0 {
			hits = append(hits, scored{m: m, s: score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].s != hits[j].s {
			return hits[i].s > hits[j].s
		}
		return hits[i].m.ID < hits[j].m.ID
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	out := make([]orModel, 0, len(hits))
	for _, h := range hits {
		out = append(out, h.m)
	}
	return out
}

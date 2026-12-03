package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const datasetName = "reviews"

var defaultSources = []string{
	"http://127.0.0.1:8099/api/wb/reviews",
	"http://127.0.0.1:8099/api/ozon/reviews",
}

type Review struct {
	Marketplace string `json:"marketplace"`
	ReviewID    string `json:"review_id"`
	Product     string `json:"product"`
	Rating      *int   `json:"rating"` // null, если оценки нет
	Text        string `json:"text"`
	Date        string `json:"date"`
	CollectedAt string `json:"collected_at"`
}

type apiResponse struct {
	Marketplace string `json:"marketplace"`
	Reviews     []struct {
		ID      string `json:"id"`
		Product string `json:"product"`
		Rating  *int   `json:"rating"`
		Text    string `json:"text"`
		Date    string `json:"date"`
	} `json:"reviews"`
}

// parse разбирает JSON API маркетплейса.
func parse(source string, body []byte, now time.Time) ([]any, error) {
	var resp apiResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("json: %w", err)
	}
	if resp.Marketplace == "" {
		return nil, fmt.Errorf("в ответе %s нет поля marketplace", source)
	}
	out := make([]any, 0, len(resp.Reviews))
	for _, r := range resp.Reviews {
		out = append(out, Review{
			Marketplace: resp.Marketplace,
			ReviewID:    r.ID,
			Product:     strings.TrimSpace(r.Product),
			Rating:      r.Rating,
			Text:        strings.TrimSpace(r.Text),
			Date:        r.Date,
			CollectedAt: now.Format(time.RFC3339),
		})
	}
	return out, nil
}

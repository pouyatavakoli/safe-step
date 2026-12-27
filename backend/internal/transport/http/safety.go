package httpapi

import (
	"net/http"

	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// safetyAPI serves the public safety configuration endpoints.
type safetyAPI struct {
	*api
	service *service.Service
}

// safetyOptionResponse matches the frontend SafetyOption type.
type safetyOptionResponse struct {
	ID          uint   `json:"id"`
	DimensionID uint   `json:"dimension_id"`
	Key         string `json:"key"`
	Label       string `json:"label"`
	IsActive    bool   `json:"is_active"`
	SortOrder   int    `json:"sort_order"`
}

// safetyDimensionResponse matches the frontend SafetyDimension type.
type safetyDimensionResponse struct {
	ID         uint                   `json:"id"`
	Key        string                 `json:"key"`
	Label      string                 `json:"label"`
	IsRequired bool                   `json:"is_required"`
	IsActive   bool                   `json:"is_active"`
	SortOrder  int                    `json:"sort_order"`
	Options    []safetyOptionResponse `json:"options"`
}

func (p *safetyAPI) dimensions(w http.ResponseWriter, _ *http.Request) {
	dimensions, err := p.service.AllDimensions()
	if err != nil {
		p.writeError(w, err)
		return
	}

	response := make([]safetyDimensionResponse, 0, len(dimensions))
	for _, d := range dimensions {
		// Include inactive rows; the frontend uses is_active to decide what to show.
		options := make([]safetyOptionResponse, 0, len(d.Options))
		for _, o := range d.Options {
			options = append(options, safetyOptionResponse{
				ID:          o.ID,
				DimensionID: o.DimensionID,
				Key:         o.Key,
				Label:       o.Label,
				IsActive:    o.IsActive,
				SortOrder:   o.SortOrder,
			})
		}
		response = append(response, safetyDimensionResponse{
			ID:         d.ID,
			Key:        d.Key,
			Label:      d.Label,
			IsRequired: d.IsRequired,
			IsActive:   d.IsActive,
			SortOrder:  d.SortOrder,
			Options:    options,
		})
	}
	p.writeJSON(w, http.StatusOK, response)
}

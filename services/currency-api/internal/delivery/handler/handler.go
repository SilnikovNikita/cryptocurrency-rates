package handler

import (
	"context"
	"cryptocurrency_rates/services/currency-api/internal/ports"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Handler struct {
	serviceApi ports.CurrencyApiService
}

func NewCurrencyApiHTTP(serviceApi ports.CurrencyApiService) (*Handler, error) {
	if serviceApi == nil {
		return nil, fmt.Errorf("NewCurrencyApiHTTP: nil ServiceApi")
	}
	return &Handler{
		serviceApi: serviceApi,
	}, nil
}

func (h *Handler) GetCurrencyData(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Symbol string `json:"symbol"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if request.Symbol == "" {
		http.Error(w, "symbol is required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	currency, err := h.serviceApi.GetQuotesByPair(ctx, request.Symbol)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(currency); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

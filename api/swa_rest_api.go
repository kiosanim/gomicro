package api

import (
	"context"
	"encoding/json"
	"github.com/kiosanim/gomicro/services"
	"net/http"
)

type SwaRestAPI struct {
	service services.Service
}

func NewAPIServer(service services.Service) *SwaRestAPI {
	return &SwaRestAPI{
		service: service,
	}
}

func (s *SwaRestAPI) StartServer(listenAddress string) error {
	http.HandleFunc("/", s.handleGetPerson)
	return http.ListenAndServe(listenAddress, nil)
}

func (s *SwaRestAPI) handleGetPerson(w http.ResponseWriter, r *http.Request) {
	person, err := s.service.GetPerson(context.Background())
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, person)
}

func writeJSON(w http.ResponseWriter, status int, value any) error {
	w.WriteHeader(status)
	w.Header().Add("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(value)
}

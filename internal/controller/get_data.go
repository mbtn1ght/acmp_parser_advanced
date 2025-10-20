package v1

import (
	"encoding/json"
	"github.com/rs/zerolog/log"
	"mono/internal/usecase"
	"net/http"
)

func HandlerGetData(w http.ResponseWriter, r *http.Request) {
	log.Info().Msg("GET GetData called")

	row, err := usecase.GetData()
	if err != nil {
		log.Error().Err(err).Msg("failed to fetch data")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	log.Info().Msg("successfully fetched first row")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(row)
}

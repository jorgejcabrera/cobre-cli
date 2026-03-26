package rest

import "net/http"

type statusResponse struct {
	Status string `json:"status"`
}

func Livez(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, http.StatusOK, statusResponse{Status: "ok"})
}

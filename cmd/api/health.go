package api

import (
	"net/http"
)

func HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(200) //http.StatusOK)
	w.Write([]byte("Healthy"))
}

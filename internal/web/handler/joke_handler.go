package handler

import (
	"argos/internal/util"
	"encoding/json"
	"net/http"
)

func GetDadJoke(w http.ResponseWriter, r *http.Request) {
	joke, err := util.GetDadJokes()
	if err != nil {
		http.Error(w, `{"error":"failed to fetch joke"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(joke) // returns {"joke":"..."}
}

func GetJokes(w http.ResponseWriter, r *http.Request) {
	joke, err := util.GetDadJokes()
	if err != nil {
		http.Error(w, `{"error":"failed to fetch joke"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(joke) // returns {"joke":"..."}
}

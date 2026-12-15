package util

import (
	"encoding/json"
	"net/http"
	"time"
)

type DadJokeStruct struct {
	ID     string `json:"id"`
	Joke   string `json:"joke"`
	Status int    `json:"status"`
}
type JokeStruct struct {
	Joke string `json:"joke"`
}

func GetDadJokes() (JokeStruct, error) {
	url := "https://icanhazdadjoke.com/"
	client := &http.Client{Timeout: 1 * time.Second}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return JokeStruct{}, err
	}
	req.Header.Add("Accept", "application/json")

	res, err := client.Do(req)
	if err != nil {
		return JokeStruct{}, err
	}
	defer res.Body.Close()

	var cont JokeStruct
	if err := json.NewDecoder(res.Body).Decode(&cont); err != nil {
		return JokeStruct{}, err
	}

	return cont, nil
}

func GetJokes() (JokeStruct, error) {
	url := "https://icanhazdadjoke.com/"
	client := &http.Client{Timeout: 1 * time.Second}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return JokeStruct{}, err
	}
	req.Header.Add("Accept", "application/json")

	res, err := client.Do(req)
	if err != nil {
		return JokeStruct{}, err
	}
	defer res.Body.Close()

	var cont JokeStruct
	if err := json.NewDecoder(res.Body).Decode(&cont); err != nil {
		return JokeStruct{}, err
	}

	return cont, nil
}

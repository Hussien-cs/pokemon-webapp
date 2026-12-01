package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const pokeAPIURL = "https://pokeapi.co/api/v2"

// pokemonAPIResponse contains only the fields needed from PokéAPI.
type pokemonAPIResponse struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Height int    `json:"height"` // decimetres
	Weight int    `json:"weight"` // hectograms
	Types  []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Sprites struct {
		FrontDefault string `json:"front_default"`
		Other        struct {
			OfficialArtwork struct {
				FrontDefault string `json:"front_default"`
			} `json:"official-artwork"`
		} `json:"other"`
	} `json:"sprites"`
}

type stat struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

type pokemon struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Types    []string `json:"types"`
	HeightM  float64  `json:"height_m"`
	WeightKG float64  `json:"weight_kg"`
	ImageURL string   `json:"image_url"`
	Stats    []stat   `json:"stats"`
}

var errNotFound = errors.New("pokemon not found")

// fetchPokemon fetches data on the server, so the browser only talks to our app.
func fetchPokemon(ctx context.Context, client *http.Client, baseURL string, id int) (pokemon, error) {
	url := fmt.Sprintf("%s/pokemon/%d/", strings.TrimRight(baseURL, "/"), id)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return pokemon{}, err
	}

	response, err := client.Do(request)
	if err != nil {
		return pokemon{}, err
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return pokemon{}, errNotFound
	}
	if response.StatusCode != http.StatusOK {
		return pokemon{}, fmt.Errorf("PokéAPI returned status %d", response.StatusCode)
	}

	var raw pokemonAPIResponse
	// Protect the web server against an unexpectedly large upstream response.
	if err := json.NewDecoder(io.LimitReader(response.Body, 5<<20)).Decode(&raw); err != nil {
		return pokemon{}, fmt.Errorf("invalid PokéAPI response: %w", err)
	}
	if raw.ID != id || raw.Name == "" {
		return pokemon{}, errors.New("PokéAPI returned incomplete data")
	}

	sort.Slice(raw.Types, func(i, j int) bool { return raw.Types[i].Slot < raw.Types[j].Slot })
	result := pokemon{
		ID:       raw.ID,
		Name:     raw.Name,
		Types:    make([]string, 0, len(raw.Types)),
		HeightM:  float64(raw.Height) / 10,
		WeightKG: float64(raw.Weight) / 10,
		ImageURL: raw.Sprites.Other.OfficialArtwork.FrontDefault,
		Stats:    make([]stat, 0, len(raw.Stats)),
	}
	if result.ImageURL == "" {
		result.ImageURL = raw.Sprites.FrontDefault
	}
	for _, item := range raw.Types {
		result.Types = append(result.Types, item.Type.Name)
	}
	for _, item := range raw.Stats {
		result.Stats = append(result.Stats, stat{Name: item.Stat.Name, Value: item.BaseStat})
	}
	return result, nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func newHandler(client *http.Client, baseURL, staticDir string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, "ok\n")
	})

	mux.HandleFunc("GET /api/pokemon/{id}", func(w http.ResponseWriter, r *http.Request) {
		idText := r.PathValue("id")
		id, err := strconv.Atoi(idText)
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "Enter a positive integer Pokémon ID.")
			return
		}

		result, err := fetchPokemon(r.Context(), client, baseURL, id)
		if err != nil {
			if errors.Is(err, errNotFound) {
				writeError(w, http.StatusNotFound, "No Pokémon found for that ID.")
				return
			}
			log.Printf("PokéAPI request for id=%d failed: %v", id, err)
			writeError(w, http.StatusBadGateway, "PokéAPI is temporarily unavailable. Try again.")
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300")
		if err := json.NewEncoder(w).Encode(result); err != nil {
			log.Printf("encode response: %v", err)
		}
	})

	mux.Handle("GET /", http.FileServer(http.Dir(staticDir)))
	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}
	client := &http.Client{Timeout: 7 * time.Second}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           newHandler(client, pokeAPIURL, "web"),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Pokédex server listening on :%s", port)
	log.Fatal(server.ListenAndServe())
}

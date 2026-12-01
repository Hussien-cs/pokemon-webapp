package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const samplePokemon = `{
  "id": 25,
  "name": "pikachu",
  "height": 4,
  "weight": 60,
  "types": [{"slot": 1, "type": {"name": "electric"}}],
  "stats": [{"base_stat": 35, "stat": {"name": "hp"}},
            {"base_stat": 90, "stat": {"name": "speed"}}],
  "sprites": {
    "front_default": "https://example.org/pikachu-small.png",
    "other": {"official-artwork": {"front_default": "https://example.org/pikachu.png"}}
  }
}`

func upstreamWithResponse(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/pokemon/25/" && r.URL.Path != "/pokemon/99999/" {
			t.Errorf("unexpected upstream path: %s", r.URL.Path)
		}
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, body)
	}))
}

func TestPokemonSuccess(t *testing.T) {
	upstream := upstreamWithResponse(t, http.StatusOK, samplePokemon)
	defer upstream.Close()
	server := newHandler(&http.Client{Timeout: time.Second}, upstream.URL, "web")

	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/pokemon/25", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var got pokemon
	if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != 25 || got.Name != "pikachu" || got.HeightM != 0.4 || got.WeightKG != 6.0 {
		t.Fatalf("unexpected Pokémon: %+v", got)
	}
	if got.ImageURL != "https://example.org/pikachu.png" || len(got.Types) != 1 || got.Types[0] != "electric" {
		t.Fatalf("unexpected art or types: %+v", got)
	}
	if len(got.Stats) != 2 || got.Stats[1].Value != 90 {
		t.Fatalf("unexpected stats: %+v", got.Stats)
	}
}

func TestInvalidID(t *testing.T) {
	server := newHandler(&http.Client{}, "http://localhost:1", "web")
	for _, path := range []string{"/api/pokemon/0", "/api/pokemon/abc", "/api/pokemon/-4"} {
		t.Run(path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			server.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("%s returned %d, want 400", path, recorder.Code)
			}
		})
	}
}

func TestPokemonNotFound(t *testing.T) {
	upstream := upstreamWithResponse(t, http.StatusNotFound, "not found")
	defer upstream.Close()
	recorder := httptest.NewRecorder()
	newHandler(upstream.Client(), upstream.URL, "web").ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/pokemon/99999", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", recorder.Code)
	}
}

func TestUpstreamFailures(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
	}{
		"upstream HTTP error": {http.StatusInternalServerError, "server error"},
		"malformed JSON":      {http.StatusOK, "not JSON"},
		"missing data":        {http.StatusOK, `{ "name": "pikachu" }`},
	} {
		t.Run(name, func(t *testing.T) {
			upstream := upstreamWithResponse(t, tc.status, tc.body)
			defer upstream.Close()
			recorder := httptest.NewRecorder()
			newHandler(upstream.Client(), upstream.URL, "web").ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/pokemon/25", nil))
			if recorder.Code != http.StatusBadGateway {
				t.Fatalf("status = %d, want 502", recorder.Code)
			}
		})
	}
}

func TestHealthAndHome(t *testing.T) {
	server := newHandler(&http.Client{}, "http://localhost:1", "web")
	for _, path := range []string{"/health", "/"} {
		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s returned %d", path, recorder.Code)
		}
	}
}

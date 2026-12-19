package weatherapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetWeather(t *testing.T) {
	t.Run("returns parsed weather on 200 OK", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/timeline/Tunisie" {
				t.Errorf("got path %q, want /timeline/Tunisie", r.URL.Path)
			}
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, `{
				"resolvedAddress": "Tunisia",
				"timezone": "Africa/Tunis",
				"description": "Clear conditions",
				"currentConditions": {
					"temp": 22.5,
					"humidity": 60,
					"conditions": "Clear"
				}
			}`)
		}))
		defer ts.Close()

		client := NewWeatherClient(ts.URL + "/")
		got, err := client.GetWeather("timeline/Tunisie")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if got.Address != "Tunisia" || got.CurrentConditions.Temp != 22.5 {
			t.Errorf("unexpected response: %+v", got)
		}
	})

	t.Run("returns error on non-200 status", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer ts.Close()

		client := NewWeatherClient(ts.URL + "/")
		_, err := client.GetWeather("timeline/InvalidCity")
		if err == nil {
			t.Fatal("expected error for 404, got nil")
		}
	})

	t.Run("returns error on invalid JSON", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, `{not valid json`)
		}))
		defer ts.Close()

		client := NewWeatherClient(ts.URL + "/")
		_, err := client.GetWeather("timeline/Tunisie")
		if err == nil {
			t.Fatal("expected decode error, got nil")
		}
	})
}

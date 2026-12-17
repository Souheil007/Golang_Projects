package githubactivity

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const DefaultBaseURL = "https://api.github.com"

func FetchEvents(baseURL, username string) ([]Event, error) {
	url := fmt.Sprintf("%s/users/%s/events", baseURL, username)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "github-activity-cli")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("user %q not found", username)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed: %s", resp.Status)
	}
	var events []Event
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return nil, err
	}
	return events, nil

}

func TestFetchEvents1(t *testing.T) {
	t.Run("Testing Fetch events", func(t *testing.T) {

		_, err := FetchEvents(DefaultBaseURL, "Souheil007")
		if err != nil {
			t.Errorf("problem %q", err)
		}
		//fmt.Print(events)
	})
}
func TestFetchEvents2(t *testing.T) {
	t.Run("returns parsed events on 200 OK", func(t *testing.T) {
		// fake github launches the local server http://127.0.0.1:54321 and do not run the request immediately ,
		// it is only run when we call FetchEvents
		fakeGitHub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/users/Souheil007/events" {
				t.Errorf("got path %q, want /users/Souheil007/events", r.URL.Path)
			}
			w.WriteHeader(http.StatusOK)
			// each call to the local server , even we are calling a subset of the server like server/username/dummy
			// it gonna return the fmt.Fprint here
			fmt.Fprint(w, `[{"id":"1","type":"WatchEvent","repo":{"name":"Souheil007/go-app"}}]`)
		}))
		defer fakeGitHub.Close()
		fmt.Print(fakeGitHub.URL)
		events, err := FetchEvents(fakeGitHub.URL, "Souheil007")
		fmt.Print(events)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(events) != 1 || events[0].Type != "WatchEvent" {
			t.Errorf("unexpected events: %+v", events)
		}
	})

	t.Run("returns error on 404", func(t *testing.T) {
		fakeGitHub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer fakeGitHub.Close()

		_, err := FetchEvents(fakeGitHub.URL, "nobody")
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
	})
}

func TestGithub(t *testing.T) {
	t.Run("Pinging the github repo", func(t *testing.T) {
		status, err := Ping("Souheil007")
		if err != nil {
			fmt.Print(err)
		}
		fmt.Print(status)
	})

}

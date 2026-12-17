package githubactivity

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type Actor struct {
	ID    int    `json:"id"`
	Login string `json:"login"`
}

type Repo struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Commit struct {
	SHA     string `json:"sha"`
	Message string `json:"message"`
}

type Payload struct {
	Action  string   `json:"action"`
	Ref     string   `json:"ref"`
	RefType string   `json:"ref_type"`
	Size    int      `json:"size"`
	Commits []Commit `json:"commits"`
}

type Event struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Actor     Actor     `json:"actor"`
	Repo      Repo      `json:"repo"`
	Payload   Payload   `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
}

func Ping(username string) (string, error) {
	url := "https://api.github.com/users/" + username + "/events"
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return "", fmt.Errorf("user %q not found", username)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API request failed: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile("data.json")
	if err != nil {
		return "", err
	}
	var events []Event
	json.Unmarshal(data, &events)
	for i, v := range events {
		fmt.Println(i)
		fmt.Print(v.Type)
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, body, "", "  "); err != nil {
		return "", err
	}
	os.WriteFile("data.json", pretty.Bytes(), 0644)
	return resp.Status, nil
}

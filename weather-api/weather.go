package weatherapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type WeatherResponse struct {
	Address           string            `json:"resolvedAddress"`
	Timezone          string            `json:"timezone"`
	Description       string            `json:"description"`
	CurrentConditions CurrentConditions `json:"currentConditions"`
}
type CurrentConditions struct {
	Temp       float64 `json:"temp"`
	Humidity   float64 `json:"humidity"`
	Conditions string  `json:"conditions"`
}
type WeatherClient struct {
	Url        string
	HTTPClient *http.Client
}

func NewWeatherClient(baseUrl string) *WeatherClient {
	return &WeatherClient{
		Url:        baseUrl,
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}
}

type WeatherFetcher interface {
	GetWeather(city string) (WeatherResponse, error)
}

func (w *WeatherClient) GetWeather(city string) (WeatherResponse, error) {
	full_url := w.Url + city
	req, err := http.NewRequest(http.MethodGet, full_url, nil)
	if err != nil {
		return WeatherResponse{}, err
	}
	resp, err := w.HTTPClient.Do(req)
	if err != nil {
		return WeatherResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return WeatherResponse{}, fmt.Errorf("weather API error: %s", resp.Status)
	}
	var result WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return WeatherResponse{}, err
	}
	//jsonData, _ := json.MarshalIndent(result, "", " ")
	//os.WriteFile("data.json", jsonData, 0644)
	return result, nil
}

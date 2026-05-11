package main

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"net/http"
	"strings"
	"time"
)

type apiConfigData struct {
	OpenWeatherMapApiKey string `json:"OpenWeatherMapApiKey"`
}

type weatherAPIResponse struct {
	Name string `json:"name"`

	Coord struct {
		Lon float64 `json:"lon"`
		Lat float64 `json:"lat"`
	} `json:"coord"`

	Sys struct {
		Country string `json:"country"`
		Sunrise int64  `json:"sunrise"`
		Sunset  int64  `json:"sunset"`
	} `json:"sys"`

	Main struct {
		Temp      float64 `json:"temp"`
		FeelsLike float64 `json:"feels_like"`
		TempMin   float64 `json:"temp_min"`
		TempMax   float64 `json:"temp_max"`
		Pressure  int     `json:"pressure"`
		Humidity  int     `json:"humidity"`
	} `json:"main"`

	Weather []struct {
		Main        string `json:"main"`
		Description string `json:"description"`
	} `json:"weather"`

	Wind struct {
		Speed float64 `json:"speed"`
	} `json:"wind"`

	Cod int `json:"cod"`
}

type weatherResponse struct {
	City        string  `json:"city"`
	Country     string  `json:"country"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Temperature float64 `json:"temperature_celsius"`
	FeelsLike   float64 `json:"feels_like_celsius"`
	TempMin     float64 `json:"temp_min_celsius"`
	TempMax     float64 `json:"temp_max_celsius"`
	Humidity    int     `json:"humidity"`
	Pressure    int     `json:"pressure"`
	Condition   string  `json:"condition"`
	Description string  `json:"description"`
	WindSpeed   float64 `json:"wind_speed"`
	Sunrise     string  `json:"sunrise"`
	Sunset      string  `json:"sunset"`
}

func main() {
	http.HandleFunc("/hello", hello)
	http.HandleFunc("/weather/", weatherHandler)
	http.ListenAndServe(":8080", nil)
}

func hello(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Namaste from HARSH :-) !\n"))
}

func weatherHandler(w http.ResponseWriter, r *http.Request) {
	parts := strings.SplitN(r.URL.Path, "/", 3)
	if len(parts) < 3 || parts[2] == "" {
		http.Error(w, "City not specified", http.StatusBadRequest)
		return
	}
	city := parts[2]

	data, err := query(city)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func loadApiConfig(filename string) (apiConfigData, error) {
	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		return apiConfigData{}, err
	}

	var c apiConfigData
	if err := json.Unmarshal(bytes, &c); err != nil {
		return apiConfigData{}, err
	}

	return c, nil
}

func query(city string) (weatherResponse, error) {
	apiConfig, err := loadApiConfig(".apiConfig")
	if err != nil {
		return weatherResponse{}, err
	}

	url := "https://api.openweathermap.org/data/2.5/weather?APPID=" +
		apiConfig.OpenWeatherMapApiKey +
		"&q=" + city +
		"&units=metric"

	resp, err := http.Get(url)
	if err != nil {
		return weatherResponse{}, err
	}
	defer resp.Body.Close()

	var apiData weatherAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiData); err != nil {
		return weatherResponse{}, err
	}

	if apiData.Cod != 200 {
		return weatherResponse{}, errors.New("invalid city name")
	}

	// Convert sunrise/sunset
	sunrise := time.Unix(apiData.Sys.Sunrise, 0).Format("15:04:05")
	sunset := time.Unix(apiData.Sys.Sunset, 0).Format("15:04:05")

	response := weatherResponse{
		City:        apiData.Name,
		Country:     apiData.Sys.Country,
		Latitude:    apiData.Coord.Lat,
		Longitude:   apiData.Coord.Lon,
		Temperature: apiData.Main.Temp,
		FeelsLike:   apiData.Main.FeelsLike,
		TempMin:     apiData.Main.TempMin,
		TempMax:     apiData.Main.TempMax,
		Humidity:    apiData.Main.Humidity,
		Pressure:    apiData.Main.Pressure,
		Condition:   apiData.Weather[0].Main,
		Description: apiData.Weather[0].Description,
		WindSpeed:   apiData.Wind.Speed,
		Sunrise:     sunrise,
		Sunset:      sunset,
	}
	return response, nil
}

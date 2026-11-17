package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"weather-station/internal/cache"
	"weather-station/internal/fmi"
	"weather-station/internal/httpapi"
	"weather-station/internal/waterlevel"
	"weather-station/internal/weather"
)

func handler(staticDir string, service *waterlevel.Service, now func() time.Time) http.Handler {
	return handlerWithWeather(staticDir, service, nil, nil, now)
}

func handlerWithWeather(staticDir string, service *waterlevel.Service, weatherService *weather.Service, location *weather.Location, now func() time.Time) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/water-level/hamina", httpapi.API{Service: service, Now: now})
	if weatherService != nil {
		mux.Handle("/api/weather/cottage", httpapi.CottageWeatherAPI{Service: weatherService, Requested: location, Now: now})
	}
	mux.Handle("/", http.FileServer(http.Dir(staticDir)))
	return mux
}

func main() {
	c, err := loadConfig(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	service := waterlevel.NewService(fmi.NewClient(c.sourceURL), cache.Store{Dir: c.cacheDir}, c.now)
	service.Run(context.Background())
	location := weather.DefaultCottageLocation()
	weatherClient := fmi.NewClient(c.sourceURL)
	weatherClient.CottageLocation = location
	weatherService := weather.NewService(weatherClient, cache.Store{Dir: c.cacheDir, CottageLocation: &location}, c.now)
	weatherService.Run(context.Background())
	log.Printf("Keskeneräinen kehitysrunko: http://%s", c.listen)
	log.Fatal(http.ListenAndServe(c.listen, handlerWithWeather(c.staticDir, service, weatherService, &location, c.now)))
}

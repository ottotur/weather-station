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
	"weather-station/internal/offshore"
	"weather-station/internal/waterlevel"
	"weather-station/internal/weather"
)

func handler(staticDir string, service *waterlevel.Service, now func() time.Time) http.Handler {
	return handlerWithWeather(staticDir, service, nil, nil, now)
}

func handlerWithWeather(staticDir string, service *waterlevel.Service, weatherService *weather.Service, location *weather.Location, now func() time.Time) http.Handler {
	return handlerWithWeatherPair(staticDir, service, weatherService, nil, location, now)
}

func handlerWithWeatherPair(staticDir string, service *waterlevel.Service, weatherService, harmonieService *weather.Service, location *weather.Location, now func() time.Time) http.Handler {
	return handlerWithOffshore(staticDir, service, weatherService, harmonieService, location, "", nil, nil, now)
}

func handlerWithOffshore(staticDir string, service *waterlevel.Service, weatherService, harmonieService *weather.Service, location *weather.Location, cottageName string, waveService *offshore.Service, waveLocation *httpapi.OffshoreLocation, now func() time.Time) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/water-level/hamina", httpapi.API{Service: service, Now: now})
	if weatherService != nil {
		mux.Handle("/api/weather/cottage", httpapi.CottageWeatherAPI{Service: weatherService, Harmonie: harmonieService, Requested: location, Name: cottageName, Now: now})
	}
	mux.Handle("/api/weather/offshore", httpapi.OffshoreAPI{Service: waveService, Requested: waveLocation, Now: now})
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
	location := c.locations.Cottage.Location
	weatherClient := fmi.NewClient(c.sourceURL)
	weatherClient.CottageLocation = location
	weatherStore := cache.Store{Dir: c.cacheDir, CottageLocation: &location}
	weatherService := weather.NewService(fmi.CottageSource{Client: weatherClient, Name: "edited"}, cache.CottageSourceStore{Store: weatherStore, Source: "edited"}, c.now)
	harmonieService := weather.NewService(fmi.CottageSource{Client: weatherClient, Name: "harmonie"}, cache.CottageSourceStore{Store: weatherStore, Source: "harmonie"}, c.now)
	weather.Pair{Edited: weatherService, Harmonie: harmonieService, Now: c.now}.Run(context.Background())
	var waveService *offshore.Service
	var waveLocation *httpapi.OffshoreLocation
	if c.locations.Offshore != nil {
		waveLocation = &httpapi.OffshoreLocation{Location: c.locations.Offshore.Location, Name: c.locations.Offshore.Name}
		waveService = offshore.NewService(fmi.OffshoreSource{Client: fmi.NewClient(c.sourceURL), Location: waveLocation.Location}, cache.OffshoreStore{Store: cache.Store{Dir: c.cacheDir}, Location: waveLocation.Location}, c.now)
		waveService.Run(context.Background())
	}
	log.Printf("Keskeneräinen kehitysrunko: http://%s", c.listen)
	log.Fatal(http.ListenAndServe(c.listen, handlerWithOffshore(c.staticDir, service, weatherService, harmonieService, &location, c.locations.Cottage.Name, waveService, waveLocation, c.now)))
}

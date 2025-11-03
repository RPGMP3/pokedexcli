// pokeapi.go
package main

import (
    "encoding/json"
    "fmt"
    "net/http"
)

type locationAreasResponse struct {
    Count    int       `json:"count"`
    Next     *string   `json:"next"`
    Previous *string   `json:"previous"`
    Results  []struct {
        Name string `json:"name"`
        URL  string `json:"url"`
    } `json:"results"`
}

func getLocationAreas(url string) (locationAreasResponse, error) {
    var out locationAreasResponse

    res, err := http.Get(url)
    if err != nil {
        return out, fmt.Errorf("request error: %w", err)
    }
    defer res.Body.Close()

    if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
        return out, fmt.Errorf("decode error: %w", err)
    }
    return out, nil
}


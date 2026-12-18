package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type placesResp struct {
	Places []struct {
		ID          string `json:"id"`
		DisplayName struct {
			Text string `json:"text"`
		} `json:"displayName"`
		Address  string `json:"formattedAddress"`
		Location struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"location"`
		Rating float64 `json:"rating"`
		Count  int     `json:"userRatingCount"`
		Phone  string  `json:"internationalPhoneNumber"`
		Hours  struct {
			Periods []struct {
				Open  *placeTime `json:"open"`
				Close *placeTime `json:"close"`
			} `json:"periods"`
		} `json:"regularOpeningHours"`
	} `json:"places"`
}

type placeTime struct {
	Day    int `json:"day"`
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
}

// fetchPlaces runs a Google Places API (New) text search and maps results to Cafe rows.
func fetchPlaces(ctx context.Context, key, query string) ([]Cafe, error) {
	body, _ := json.Marshal(map[string]any{"textQuery": query, "maxResultCount": 20})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://places.googleapis.com/v1/places:searchText", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", key)
	req.Header.Set("X-Goog-FieldMask", "places.id,places.displayName,places.formattedAddress,places.location,places.rating,places.userRatingCount,places.internationalPhoneNumber,places.regularOpeningHours")
	res, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("places api returned %s", res.Status)
	}
	var pr placesResp
	if err := json.NewDecoder(res.Body).Decode(&pr); err != nil {
		return nil, err
	}
	out := make([]Cafe, 0, len(pr.Places))
	for _, p := range pr.Places {
		var h Hours
		for d := range h {
			h[d] = [2]float64{-1, -1}
		}
		for _, per := range p.Hours.Periods {
			if per.Open == nil {
				continue
			}
			if per.Close == nil { // open 24/7
				for d := range h {
					h[d] = [2]float64{0, 24}
				}
				break
			}
			d := per.Open.Day % 7
			o := float64(per.Open.Hour) + float64(per.Open.Minute)/60
			c := float64(per.Close.Hour) + float64(per.Close.Minute)/60
			if per.Close.Day != per.Open.Day {
				c += 24
			}
			if h[d][0] < 0 {
				h[d] = [2]float64{o, c}
			} else { // split shifts: widen the window
				if o < h[d][0] {
					h[d][0] = o
				}
				if c > h[d][1] {
					h[d][1] = c
				}
			}
		}
		out = append(out, Cafe{
			PlaceID: p.ID, Name: p.DisplayName.Text, Address: p.Address,
			Lat: p.Location.Latitude, Lng: p.Location.Longitude,
			Rating: p.Rating, Reviews: p.Count, Phone: p.Phone, Hours: h,
		})
	}
	return out, nil
}

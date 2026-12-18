package main

import "time"

// Hours holds [open, close] per weekday (0 = Sunday) in Nairobi decimal hours.
// {-1,-1} means closed; close > 24 means it runs past midnight.
type Hours [7][2]float64

type Cafe struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PlaceID   string    `gorm:"uniqueIndex;not null" json:"placeId"`
	Name      string    `gorm:"not null" json:"name"`
	Area      string    `gorm:"index" json:"area"`
	Address   string    `json:"address"`
	Lat       float64   `json:"lat"`
	Lng       float64   `json:"lng"`
	Rating    float64   `json:"rating"`
	Reviews   int       `json:"reviews"`
	Phone     string    `json:"phone"`
	Tags      []string  `gorm:"serializer:json;type:jsonb" json:"tags"`
	Hours     Hours     `gorm:"serializer:json;type:jsonb" json:"-"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

type CafeView struct {
	Cafe
	OpenNow    bool     `json:"openNow"`
	Status     string   `json:"status"`
	DistanceKm *float64 `json:"distanceKm,omitempty"`
}

package schema

import "time"

// What is being parsed? Hardcoded go structs for the output data.
// TODO: Down the road this should be fully dynamic from a yaml/db field

type EventSchema struct {
	// Identity
	ID        string `json:"id" validate:"required,uuid4"`
	SourceURL string `json:"source_url" validate:"required,url"`

	// Data
	Title       string `json:"title" validate:"required,min=3,max=255"`
	Description string `json:"description" validate:"required,max=1000"`

	// Time
	StartTime time.Time  `json:"start_time"`
	EndTime   *time.Time `json:"end_time"`

	// Where
	VenueName    string `json:"venue_name" validate:"required,min=3,max=255"`
	VenueAddress string `json:"venue_address" validate:"required,min=3,max=255"`
	VenueCity    string `json:"venue_city" validate:"required,min=3,max=255"`

	// Economics
	Price *float64 `json:"price" validate:"omitempty,gte=0"`

	// Meta
	ScrapedAt time.Time `json:"scraped_at"`
	Version   int       `json:"version" validate:"required,min=1"`
}

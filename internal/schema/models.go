package schema

import "time"

// What is being parsed? Hardcoded go structs for the output data.
// TODO: Down the road this should be fully dynamic from a yaml/db field

type EventSchema struct {
	// Data
	Title       string `json:"title" validate:"required,min=3,max=255"`
	Description string `json:"description" validate:"required"`

	// Time
	StartTime time.Time  `json:"start_time"`
	EndTime   *time.Time `json:"end_time"`

	// Where
	VenueName    string `json:"venue_name" validate:"required,min=3,max=255"`
	VenueAddress string `json:"venue_address" validate:"required,min=3,max=255"`
	VenueCity    string `json:"venue_city" validate:"required,min=3,max=255"`

	// Economics
	Price *float64 `json:"price" validate:"omitempty,gte=0"`
}

// TODO: Track metadata seperately to the EventSchema. The metadata stays fix for all Schemas so should be defined a level higher.

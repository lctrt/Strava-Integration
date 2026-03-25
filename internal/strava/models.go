package strava

import (
	"time"
)

type Activity struct {
	ID                   int64           `json:"id"`
	Name                 string          `json:"name"`
	Type                 string          `json:"type"`
	StartDate            time.Time       `json:"start_date"`
	StartDateLocal       time.Time       `json:"start_date_local"`
	Distance             float64         `json:"distance"`
	ElevationGain        float64         `json:"elevation_gain"`
	AverageSpeed         float64         `json:"average_speed"`
	MaxSpeed             float64         `json:"max_speed"`
	AverageHeartrate     float64         `json:"average_heartrate"`
	MaxHeartrate         float64         `json:"max_heartrate"`
	RelativeEffort       int             `json:"relative_effort"`
	WeightedAveragePower float64         `json:"weighted_average_power"`
	SegmentEfforts       []SegmentEffort `json:"segment_efforts"`
}

type SegmentEffort struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	Segment          Segment `json:"segment"`
	ElapsedTime      int     `json:"elapsed_time"`
	MovingTime       int     `json:"moving_time"`
	AverageSpeed     float64 `json:"average_speed"`
	AveragePower     float64 `json:"average_power"`
	AverageHeartrate float64 `json:"average_heartrate"`
	MaxHeartrate     float64 `json:"max_heartrate"`
}

type Segment struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Distance      float64 `json:"distance"`
	ElevationGain float64 `json:"elevation_gain"`
	AverageGrade  float64 `json:"average_grade"`
}

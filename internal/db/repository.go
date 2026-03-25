package db

import (
	"database/sql"
	"strava-integration/internal/strava"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetLastActivityTime() (time.Time, error) {
	var t time.Time
	err := r.db.QueryRow("SELECT COALESCE(MAX(start_time), '1970-01-01') FROM activities").Scan(&t)
	return t, err
}

func (r *Repository) UpsertActivity(a *strava.Activity) error {
	_, err := r.db.Exec(`
		INSERT INTO activities (id, name, type, start_time, distance, elevation_gain,
			heart_rate_avg, heart_rate_max, relative_effort, weighted_avg_power, avg_speed, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, CURRENT_TIMESTAMP)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			type = EXCLUDED.type,
			start_time = EXCLUDED.start_time,
			distance = EXCLUDED.distance,
			elevation_gain = EXCLUDED.elevation_gain,
			heart_rate_avg = EXCLUDED.heart_rate_avg,
			heart_rate_max = EXCLUDED.heart_rate_max,
			relative_effort = EXCLUDED.relative_effort,
			weighted_avg_power = EXCLUDED.weighted_avg_power,
			avg_speed = EXCLUDED.avg_speed,
			updated_at = CURRENT_TIMESTAMP`,
		a.ID, a.Name, a.Type, a.StartDateLocal, a.Distance, a.ElevationGain,
		a.AverageHeartrate, a.MaxHeartrate, a.RelativeEffort, a.WeightedAveragePower, a.AverageSpeed)
	return err
}

func (r *Repository) UpsertSegment(se *strava.SegmentEffort, activityID int64) error {
	_, err := r.db.Exec(`
		INSERT INTO segments (id, activity_id, name, distance, elevation_gain, average_grade,
			elapsed_time, moving_time, avg_speed, avg_power, avg_heartrate, max_heartrate)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			distance = EXCLUDED.distance,
			elevation_gain = EXCLUDED.elevation_gain,
			average_grade = EXCLUDED.average_grade,
			elapsed_time = EXCLUDED.elapsed_time,
			moving_time = EXCLUDED.moving_time,
			avg_speed = EXCLUDED.avg_speed,
			avg_power = EXCLUDED.avg_power,
			avg_heartrate = EXCLUDED.avg_heartrate,
			max_heartrate = EXCLUDED.max_heartrate`,
		se.ID, activityID, se.Name, se.Segment.Distance, se.Segment.ElevationGain,
		se.Segment.AverageGrade, se.ElapsedTime, se.MovingTime, se.AverageSpeed,
		se.AveragePower, se.AverageHeartrate, se.MaxHeartrate)
	return err
}

func (r *Repository) GetActivityCount() (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM activities").Scan(&count)
	return count, err
}

func (r *Repository) GetSegmentCount() (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM segments").Scan(&count)
	return count, err
}

type ActivityWithSegments struct {
	ActivityID     int64
	ActivityName   string
	ActivityType   string
	StartTime      time.Time
	Distance       float64
	Elevation      float64
	HRAvg          float64
	HRMax          float64
	RelativeEffort int
	WeightedPower  float64
	AvgSpeed       float64
	SegmentName    sql.NullString
	SegmentDist    sql.NullFloat64
	SegmentElev    sql.NullFloat64
	SegmentGrade   sql.NullFloat64
	SegmentTime    sql.NullInt64
	SegmentSpeed   sql.NullFloat64
	SegmentPower   sql.NullFloat64
	SegmentHR      sql.NullFloat64
}

func (r *Repository) ExportData() ([]ActivityWithSegments, error) {
	rows, err := r.db.Query(`
		SELECT 
			a.id, a.name, a.type, a.start_time, a.distance, a.elevation_gain,
			a.heart_rate_avg, a.heart_rate_max, a.relative_effort, a.weighted_avg_power, a.avg_speed,
			s.name, s.distance, s.elevation_gain, s.average_grade, s.elapsed_time, s.avg_speed, s.avg_power, s.avg_heartrate
		FROM activities a
		LEFT JOIN segments s ON s.activity_id = a.id
		ORDER BY a.start_time DESC, s.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []ActivityWithSegments
	for rows.Next() {
		var a ActivityWithSegments
		err := rows.Scan(
			&a.ActivityID, &a.ActivityName, &a.ActivityType, &a.StartTime, &a.Distance, &a.Elevation,
			&a.HRAvg, &a.HRMax, &a.RelativeEffort, &a.WeightedPower, &a.AvgSpeed,
			&a.SegmentName, &a.SegmentDist, &a.SegmentElev, &a.SegmentGrade, &a.SegmentTime, &a.SegmentSpeed, &a.SegmentPower, &a.SegmentHR,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, a)
	}
	return results, rows.Err()
}

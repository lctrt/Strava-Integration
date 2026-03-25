-- Migration: create tables for Strava activities and segments

CREATE TABLE IF NOT EXISTS activities (
    id BIGINT PRIMARY KEY,
    name VARCHAR(255),
    type VARCHAR(50),
    start_time TIMESTAMP,
    distance NUMERIC(10, 2),
    elevation_gain NUMERIC(10, 2),
    heart_rate_avg NUMERIC(6, 2),
    heart_rate_max NUMERIC(6, 2),
    relative_effort INTEGER,
    weighted_avg_power NUMERIC(8, 2),
    avg_speed NUMERIC(8, 2),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS segments (
    id BIGINT PRIMARY KEY,
    activity_id BIGINT REFERENCES activities(id) ON DELETE CASCADE,
    name VARCHAR(255),
    distance NUMERIC(10, 2),
    elevation_gain NUMERIC(10, 2),
    average_grade NUMERIC(6, 2),
    elapsed_time INTEGER,
    moving_time INTEGER,
    avg_speed NUMERIC(8, 2),
    avg_power NUMERIC(8, 2),
    avg_heartrate NUMERIC(6, 2),
    max_heartrate NUMERIC(6, 2),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_activities_start_time ON activities(start_time);
CREATE INDEX IF NOT EXISTS idx_segments_activity_id ON segments(activity_id);

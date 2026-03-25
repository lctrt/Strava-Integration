# Strava Integration

This is a tool that will grab data from the strava API, store it into a database and allow me to export a CSV.


## The features
- connect to the strava API
- a button to get the data since the last time we grabbed data.
- after we grabbed some data, I want a quick summary of what we added to the DB
- I want a CSV export button that will take all the data

## The data I want to grab
- for each activity, I want to get:
    - the type (virtual ride, ride) 
    - The time, distance and elevation
    - heart rate average and maximum
    - the relative effort when available
    - the weighted average power when available
    - the average speed
    - the segments:
        - distance, elevation, average grade
        - time speed and power for the segment
        - HR for the segment

## Testing

Run unit tests (no database required):
```bash
go test ./...
```

Run database tests (requires PostgreSQL test database):
```bash
# Create test database
createdb strava_test

# Run tests
go test ./internal/db/... -v
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| DB_HOST | Database host | localhost |
| DB_PORT | Database port | 5432 |
| DB_USER | Database username | (required) |
| DB_PASSWORD | Database password | (required) |
| DB_NAME | Database name | strava |
| SERVER_ADDR | HTTP server address | :8080 |
| STRAVA_ACCESS_TOKEN | Strava API access token | (required) |
| STRAVA_CLIENT_ID | Strava OAuth client ID | - |
| STRAVA_CLIENT_SECRET | Strava OAuth client secret | - |


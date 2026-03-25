package handlers

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"strava-integration/internal/db"
	"strava-integration/internal/strava"
)

type Handler struct {
	repo *db.Repository
}

func New(database *sql.DB) *Handler {
	return &Handler{repo: db.NewRepository(database)}
}

type PageData struct {
	ActivityCount int
	SegmentCount  int
	Summary       string
	ShowSummary   bool
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	activityCount, _ := h.repo.GetActivityCount()
	segmentCount, _ := h.repo.GetSegmentCount()

	tmpl := template.Must(template.New("index").Parse(`<!DOCTYPE html>
<html>
<head>
	<title>Strava Integration</title>
	<style>
		body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; max-width: 600px; margin: 50px auto; padding: 20px; }
		h1 { color: #333; }
		.stats { background: #f5f5f5; padding: 20px; border-radius: 8px; margin: 20px 0; }
		.btn { display: inline-block; padding: 12px 24px; margin: 5px; background: #fc4c02; color: white; text-decoration: none; border-radius: 6px; border: none; cursor: pointer; font-size: 16px; }
		.btn:hover { background: #e04400; }
		.btn:disabled { background: #ccc; cursor: not-allowed; }
		.summary { background: #e8f5e9; padding: 20px; border-radius: 8px; margin: 20px 0; }
		.error { background: #ffebee; padding: 20px; border-radius: 8px; margin: 20px 0; }
	</style>
</head>
<body>
	<h1>Strava Integration</h1>
	<div class="stats">
		<p><strong>Activities:</strong> {{.ActivityCount}}</p>
		<p><strong>Segments:</strong> {{.SegmentCount}}</p>
	</div>
	<form action="/sync" method="post">
		<button type="submit" class="btn">Sync Activities</button>
	</form>
	<a href="/export" class="btn">Export CSV</a>
	{{if .ShowSummary}}
	<div class="summary">
		<h3>Sync Summary</h3>
		{{.Summary}}
	</div>
	{{end}}
</body>
</html>`))

	data := PageData{
		ActivityCount: activityCount,
		SegmentCount:  segmentCount,
	}

	tmpl.Execute(w, data)
}

type SyncResult struct {
	ActivitiesAdded   int `json:"activities_added"`
	ActivitiesUpdated int `json:"activities_updated"`
	SegmentsAdded     int `json:"segments_added"`
	SegmentsUpdated   int `json:"segments_updated"`
}

func (h *Handler) Sync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	accessToken := os.Getenv("STRAVA_ACCESS_TOKEN")
	if accessToken == "" {
		http.Error(w, "STRAVA_ACCESS_TOKEN not set", http.StatusInternalServerError)
		return
	}

	client := strava.New(accessToken)

	lastTime, err := h.repo.GetLastActivityTime()
	if err != nil {
		log.Printf("Error getting last activity time: %v", err)
		lastTime = time.Time{}
	}

	after := lastTime.Unix()
	activities, err := client.GetAllActivities(after)
	if err != nil {
		log.Printf("Error fetching activities: %v", err)
		http.Error(w, fmt.Sprintf("Error fetching activities: %v", err), http.StatusInternalServerError)
		return
	}

	result := SyncResult{}

	for _, a := range activities {
		err := h.repo.UpsertActivity(&a)
		if err != nil {
			log.Printf("Error upserting activity %d: %v", a.ID, err)
			continue
		}

		existingCount, _ := h.repo.GetSegmentCount()
		for _, se := range a.SegmentEfforts {
			err := h.repo.UpsertSegment(&se, a.ID)
			if err != nil {
				log.Printf("Error upserting segment %d: %v", se.ID, err)
				continue
			}
		}
		newCount, _ := h.repo.GetSegmentCount()
		result.SegmentsAdded += newCount - existingCount
	}

	newActivityCount, _ := h.repo.GetActivityCount()
	result.ActivitiesAdded = len(activities)

	activityCount, _ := h.repo.GetActivityCount()
	if activityCount > newActivityCount {
		result.ActivitiesUpdated = activityCount - newActivityCount
	}

	w.Header().Set("Content-Type", "text/html")
	tmpl := template.Must(template.New("index").Parse(`<!DOCTYPE html>
<html>
<head>
	<title>Strava Integration</title>
	<style>
		body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; max-width: 600px; margin: 50px auto; padding: 20px; }
		h1 { color: #333; }
		.stats { background: #f5f5f5; padding: 20px; border-radius: 8px; margin: 20px 0; }
		.btn { display: inline-block; padding: 12px 24px; margin: 5px; background: #fc4c02; color: white; text-decoration: none; border-radius: 6px; border: none; cursor: pointer; font-size: 16px; }
		.btn:hover { background: #e04400; }
		.summary { background: #e8f5e9; padding: 20px; border-radius: 8px; margin: 20px 0; }
		.error { background: #ffebee; padding: 20px; border-radius: 8px; margin: 20px 0; }
	</style>
</head>
<body>
	<h1>Strava Integration</h1>
	<div class="stats">
		<p><strong>Activities:</strong> {{.ActivityCount}}</p>
		<p><strong>Segments:</strong> {{.SegmentCount}}</p>
	</div>
	<form action="/sync" method="post">
		<button type="submit" class="btn">Sync Activities</button>
	</form>
	<a href="/export" class="btn">Export CSV</a>
	<div class="summary">
		<h3>Sync Complete</h3>
		<p>Activities added: {{.Result.ActivitiesAdded}}</p>
		<p>Segments added: {{.Result.SegmentsAdded}}</p>
	</div>
	<a href="/">Back to Home</a>
</body>
</html>`))

	segmentCount, _ := h.repo.GetSegmentCount()
	data := struct {
		PageData
		Result SyncResult
	}{
		PageData: PageData{
			ActivityCount: activityCount,
			SegmentCount:  segmentCount,
			ShowSummary:   true,
		},
		Result: result,
	}

	tmpl.Execute(w, data)
}

func (h *Handler) Export(w http.ResponseWriter, r *http.Request) {
	data, err := h.repo.ExportData()
	if err != nil {
		log.Printf("Error exporting data: %v", err)
		http.Error(w, fmt.Sprintf("Error exporting data: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=strava_export.csv")

	writer := csv.NewWriter(w)
	defer writer.Flush()

	writer.Write([]string{
		"Activity ID", "Activity Name", "Type", "Start Time", "Distance (m)", "Elevation (m)",
		"Heart Rate Avg", "Heart Rate Max", "Relative Effort", "Weighted Avg Power", "Avg Speed",
		"Segment Name", "Segment Distance", "Segment Elevation", "Segment Grade",
		"Segment Time", "Segment Avg Speed", "Segment Avg Power", "Segment Avg HR",
	})

	for _, row := range data {
		writer.Write([]string{
			strconv.FormatInt(row.ActivityID, 10),
			row.ActivityName,
			row.ActivityType,
			row.StartTime.Format(time.RFC3339),
			strconv.FormatFloat(row.Distance, 'f', 2, 64),
			strconv.FormatFloat(row.Elevation, 'f', 2, 64),
			strconv.FormatFloat(row.HRAvg, 'f', 2, 64),
			strconv.FormatFloat(row.HRMax, 'f', 2, 64),
			strconv.Itoa(row.RelativeEffort),
			strconv.FormatFloat(row.WeightedPower, 'f', 2, 64),
			strconv.FormatFloat(row.AvgSpeed, 'f', 2, 64),
			nullString(row.SegmentName),
			nullFloat(row.SegmentDist),
			nullFloat(row.SegmentElev),
			nullFloat(row.SegmentGrade),
			nullInt(row.SegmentTime),
			nullFloat(row.SegmentSpeed),
			nullFloat(row.SegmentPower),
			nullFloat(row.SegmentHR),
		})
	}
}

func nullString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

func nullFloat(nf sql.NullFloat64) string {
	if nf.Valid {
		return strconv.FormatFloat(nf.Float64, 'f', 2, 64)
	}
	return ""
}

func nullInt(ni sql.NullInt64) string {
	if ni.Valid {
		return strconv.FormatInt(ni.Int64, 10)
	}
	return ""
}

func init() {
	_ = json.Marshal
}

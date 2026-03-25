package strava

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"
)

type Client struct {
	AccessToken string
	BaseURL     string
	httpClient  *http.Client
}

func New(accessToken string) *Client {
	return &Client{
		AccessToken: accessToken,
		BaseURL:     "https://www.strava.com/api/v3",
		httpClient:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) GetActivities(before, after int64, page, perPage int) ([]Activity, error) {
	url := fmt.Sprintf("%s/athlete/activities?before=%d&after=%d&page=%d&per_page=%d",
		c.BaseURL, before, after, page, perPage)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("strava API error: %s %s", resp.Status, body)
	}

	var activities []Activity
	if err := json.NewDecoder(resp.Body).Decode(&activities); err != nil {
		return nil, err
	}

	return activities, nil
}

func (c *Client) GetAllActivities(after int64) ([]Activity, error) {
	var all []Activity
	page := 1
	perPage := 200

	for {
		activities, err := c.GetActivities(0, after, page, perPage)
		if err != nil {
			return nil, err
		}
		if len(activities) == 0 {
			break
		}
		all = append(all, activities...)
		page++
		if len(activities) < perPage {
			break
		}
	}

	return all, nil
}

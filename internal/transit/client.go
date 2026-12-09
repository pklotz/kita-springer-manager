package transit

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const defaultBaseURL = "https://transport.opendata.ch/v1"

type Client struct {
	http    *http.Client
	baseURL string
}

func NewClient() *Client {
	return &Client{http: &http.Client{Timeout: 10 * time.Second}, baseURL: defaultBaseURL}
}

// NewClientWithBaseURL creates a client against an alternate opendata endpoint
// (used for tests).
func NewClientWithBaseURL(baseURL string) *Client {
	return &Client{http: &http.Client{Timeout: 10 * time.Second}, baseURL: baseURL}
}

// statusError builds an error for a non-200 response including a bounded body snippet.
func statusError(prefix string, resp *http.Response) error {
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
	snippet := strings.TrimSpace(string(b))
	if snippet == "" {
		return fmt.Errorf("%s returned %d", prefix, resp.StatusCode)
	}
	return fmt.Errorf("%s returned %d: %s", prefix, resp.StatusCode, snippet)
}

type ConnectionsResponse struct {
	Connections []Connection `json:"connections"`
}

type Connection struct {
	From     *Checkpoint `json:"from"`
	To       *Checkpoint `json:"to"`
	Duration string      `json:"duration"`
	Sections []Section   `json:"sections"`
}

type Checkpoint struct {
	Station   *Station `json:"station"`
	Departure string   `json:"departure"`
	Arrival   string   `json:"arrival"`
	Platform  string   `json:"platform"`
}

type Station struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Coordinate *Coordinate `json:"coordinate,omitempty"`
}

// Coordinate uses opendata.ch's convention: x=latitude, y=longitude (WGS84).
type Coordinate struct {
	Type string  `json:"type,omitempty"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

type Section struct {
	Journey   *Journey    `json:"journey"`
	Walk      *Walk       `json:"walk"`
	Departure *Checkpoint `json:"departure"`
	Arrival   *Checkpoint `json:"arrival"`
}

type Journey struct {
	Name         string     `json:"name"`
	Category     string     `json:"category"`
	CategoryCode FlexString `json:"categoryCode,omitempty"`
	Number       FlexString `json:"number"`
	Operator     string     `json:"operator,omitempty"`
	To           string     `json:"to,omitempty"`
}

// FlexString decodes a JSON string, number or null into a string. opendata.ch
// switched journey.categoryCode from string to number (Dec 2026), which broke
// decoding of the whole connections response; accept both to stay robust.
type FlexString string

func (f *FlexString) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*f = ""
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*f = FlexString(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return fmt.Errorf("expected string or number, got %s", string(b))
	}
	*f = FlexString(n.String())
	return nil
}

type Walk struct {
	Duration int `json:"duration"`
}

type StationsResponse struct {
	Stations []Station `json:"stations"`
}

// GetConnections fetches the next connections between two stops.
// Set isArrivalTime=true to treat timeStr as desired arrival time (e.g. must arrive by shift start).
// transportations is an optional coarse pre-filter (opendata.ch tokens like "bus",
// "tram", "train"); when non-empty each token is sent as a repeated `transportations`
// param. An empty slice omits the param (unchanged behaviour).
func (c *Client) GetConnections(from, to, date, timeStr string, limit int, isArrivalTime bool, transportations []string) (*ConnectionsResponse, error) {
	params := url.Values{
		"from":  {from},
		"to":    {to},
		"date":  {date},
		"time":  {timeStr},
		"limit": {fmt.Sprintf("%d", limit)},
	}
	if isArrivalTime {
		params.Set("isArrivalTime", "1")
	}
	for _, t := range transportations {
		params.Add("transportations", t)
	}
	resp, err := c.http.Get(c.baseURL + "/connections?" + params.Encode())
	if err != nil {
		return nil, fmt.Errorf("transit connections: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, statusError("transit API", resp)
	}

	var result ConnectionsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("transit connections decode: %w", err)
	}
	return &result, nil
}

// HaversineMeters returns the great-circle distance between two WGS84 points.
func HaversineMeters(lat1, lng1, lat2, lng2 float64) float64 {
	const earthR = 6371000.0
	toRad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * earthR * math.Asin(math.Sqrt(a))
}

// WalkingMinutes estimates walking time for a straight-line distance.
// Applies a 1.3× detour factor to approximate real streets vs geodesic.
func WalkingMinutes(meters float64) int {
	const metersPerMin = 83.0 // ~5 km/h
	const detour = 1.3
	if meters <= 0 {
		return 0
	}
	return int(math.Round(meters * detour / metersPerMin))
}

// Geocode resolves a free-form address to lat/lng via Nominatim (OSM).
// Per Nominatim usage policy we set a descriptive User-Agent and limit results to 1.
func (c *Client) Geocode(address string) (lat, lng float64, err error) {
	params := url.Values{
		"q":      {address},
		"format": {"json"},
		"limit":  {"1"},
	}
	req, err := http.NewRequest("GET", "https://nominatim.openstreetmap.org/search?"+params.Encode(), nil)
	if err != nil {
		return 0, 0, err
	}
	req.Header.Set("User-Agent", "kita-springer-manager/1.0 (self-hosted)")
	req.Header.Set("Accept-Language", "de")

	resp, err := c.http.Do(req)
	if err != nil {
		return 0, 0, fmt.Errorf("nominatim geocode: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, 0, statusError("nominatim", resp)
	}

	var hits []struct {
		Lat string `json:"lat"`
		Lon string `json:"lon"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&hits); err != nil {
		return 0, 0, err
	}
	if len(hits) == 0 {
		return 0, 0, fmt.Errorf("address not found")
	}
	lat, _ = strconv.ParseFloat(hits[0].Lat, 64)
	lng, _ = strconv.ParseFloat(hits[0].Lon, 64)
	return lat, lng, nil
}

func (c *Client) SearchStops(query string) (*StationsResponse, error) {
	params := url.Values{
		"query": {query},
		"type":  {"station"},
	}
	resp, err := c.http.Get(c.baseURL + "/locations?" + params.Encode())
	if err != nil {
		return nil, fmt.Errorf("transit locations: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, statusError("transit API", resp)
	}

	var result StationsResponse
	return &result, json.NewDecoder(resp.Body).Decode(&result)
}

// StopsNear returns the nearest transit stations to a coordinate.
// opendata.ch /locations uses x=latitude, y=longitude.
func (c *Client) StopsNear(lat, lng float64) (*StationsResponse, error) {
	params := url.Values{
		"x":    {strconv.FormatFloat(lat, 'f', 6, 64)},
		"y":    {strconv.FormatFloat(lng, 'f', 6, 64)},
		"type": {"station"},
	}
	resp, err := c.http.Get(c.baseURL + "/locations?" + params.Encode())
	if err != nil {
		return nil, fmt.Errorf("transit stops near: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, statusError("transit API", resp)
	}
	var result StationsResponse
	return &result, json.NewDecoder(resp.Body).Decode(&result)
}

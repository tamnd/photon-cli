// Package photon is the library behind the photon command line:
// the HTTP client, request shaping, and the typed data models for the
// Photon geocoding service by Komoot (photon.komoot.io).
//
// Photon is based on OpenStreetMap data with 700M+ places, buildings, roads,
// and POIs. It supports full-text search and reverse geocoding with no API key
// required.
package photon

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"strconv"
	"sync"
	"time"
)

// Host is the site this client talks to.
const Host = "photon.komoot.io"

// Config holds all tunable parameters for the Client.
type Config struct {
	BaseURL    string
	ReverseURL string
	UserAgent  string
	Rate       time.Duration
	Timeout    time.Duration
	Retries    int
	Lang       string
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:    "https://photon.komoot.io/api/",
		ReverseURL: "https://photon.komoot.io/reverse",
		Rate:       300 * time.Millisecond,
		Timeout:    15 * time.Second,
		Retries:    3,
		UserAgent:  "photon-cli/0.1 (tamnd87@gmail.com)",
		Lang:       "en",
	}
}

// Client talks to the Photon geocoding service over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Place is a geocoding result from the Photon API.
type Place struct {
	Name        string  `json:"name"`
	Type        string  `json:"type"`         // osm_value: city, restaurant, etc.
	Category    string  `json:"category"`     // osm_key: place, amenity, etc.
	Street      string  `json:"street"`
	HouseNumber string  `json:"house_number"`
	Postcode    string  `json:"postcode"`
	City        string  `json:"city"`
	State       string  `json:"state"`
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	Lat         float64 `json:"lat"`
	Lon         float64 `json:"lon"`
	OsmID       int64   `json:"osm_id"`
	OsmType     string  `json:"osm_type"`
}

// --- wire types (GeoJSON) ---

type wireFeatureCollection struct {
	Features []wireFeature `json:"features"`
}

type wireFeature struct {
	Geometry struct {
		Coordinates []float64 `json:"coordinates"` // [lon, lat]
	} `json:"geometry"`
	Properties wireProperties `json:"properties"`
}

type wireProperties struct {
	OsmType     string `json:"osm_type"`
	OsmID       int64  `json:"osm_id"`
	OsmKey      string `json:"osm_key"`
	OsmValue    string `json:"osm_value"`
	Name        string `json:"name"`
	Country     string `json:"country"`
	CountryCode string `json:"countrycode"`
	County      string `json:"county"`
	City        string `json:"city"`
	District    string `json:"district"`
	Locality    string `json:"locality"`
	State       string `json:"state"`
	Street      string `json:"street"`
	HouseNumber string `json:"housenumber"`
	Postcode    string `json:"postcode"`
	Type        string `json:"type"`
}

func featureToPlace(f wireFeature) Place {
	p := f.Properties
	lat, lon := 0.0, 0.0
	if len(f.Geometry.Coordinates) == 2 {
		lon = f.Geometry.Coordinates[0]
		lat = f.Geometry.Coordinates[1]
	}
	name := p.Name
	if name == "" {
		name = p.OsmValue
	}
	typ := p.OsmValue
	if typ == "" {
		typ = p.Type
	}
	return Place{
		Name:        name,
		Type:        typ,
		Category:    p.OsmKey,
		Street:      p.Street,
		HouseNumber: p.HouseNumber,
		Postcode:    p.Postcode,
		City:        p.City,
		State:       p.State,
		Country:     p.Country,
		CountryCode: p.CountryCode,
		Lat:         lat,
		Lon:         lon,
		OsmID:       p.OsmID,
		OsmType:     p.OsmType,
	}
}

// SearchPlaces performs forward geocoding: converts a free-form query into a
// list of matching places.
func (c *Client) SearchPlaces(ctx context.Context, query string, limit int, lang string) ([]Place, error) {
	params := neturl.Values{}
	params.Set("q", query)
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	l := lang
	if l == "" {
		l = c.cfg.Lang
	}
	if l != "" {
		params.Set("lang", l)
	}
	u := c.cfg.BaseURL + "?" + params.Encode()
	return c.fetchPlaces(ctx, u)
}

// ReversePlaces performs reverse geocoding: converts lat/lon into a list of
// matching places.
func (c *Client) ReversePlaces(ctx context.Context, lat, lon string, limit int, lang string) ([]Place, error) {
	params := neturl.Values{}
	params.Set("lat", lat)
	params.Set("lon", lon)
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	l := lang
	if l == "" {
		l = c.cfg.Lang
	}
	if l != "" {
		params.Set("lang", l)
	}
	u := c.cfg.ReverseURL + "?" + params.Encode()
	return c.fetchPlaces(ctx, u)
}

// NearbyPlaces searches for places matching query near the given coordinates.
func (c *Client) NearbyPlaces(ctx context.Context, query string, lat, lon float64, limit int, lang string) ([]Place, error) {
	params := neturl.Values{}
	params.Set("q", query)
	if lat != 0 {
		params.Set("lat", strconv.FormatFloat(lat, 'f', 6, 64))
	}
	if lon != 0 {
		params.Set("lon", strconv.FormatFloat(lon, 'f', 6, 64))
	}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	l := lang
	if l == "" {
		l = c.cfg.Lang
	}
	if l != "" {
		params.Set("lang", l)
	}
	u := c.cfg.BaseURL + "?" + params.Encode()
	return c.fetchPlaces(ctx, u)
}

func (c *Client) fetchPlaces(ctx context.Context, u string) ([]Place, error) {
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var fc wireFeatureCollection
	if err := json.Unmarshal(body, &fc); err != nil {
		return nil, fmt.Errorf("decode photon response: %w", err)
	}
	places := make([]Place, 0, len(fc.Features))
	for _, f := range fc.Features {
		places = append(places, featureToPlace(f))
	}
	return places, nil
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	return b, err != nil, err
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	return min(time.Duration(attempt)*500*time.Millisecond, 5*time.Second)
}

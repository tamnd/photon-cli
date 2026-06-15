package photon

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestClient(baseURL, reverseURL string) *Client {
	cfg := DefaultConfig()
	cfg.BaseURL = baseURL
	cfg.ReverseURL = reverseURL
	cfg.Rate = 0 // no pacing in tests
	cfg.Retries = 0
	return NewClient(cfg)
}

func featureCollectionJSON(features ...map[string]interface{}) []byte {
	b, _ := json.Marshal(map[string]interface{}{
		"type":     "FeatureCollection",
		"features": features,
	})
	return b
}

func parisFeature() map[string]interface{} {
	return map[string]interface{}{
		"type": "Feature",
		"geometry": map[string]interface{}{
			"type":        "Point",
			"coordinates": []float64{2.3522, 48.8566},
		},
		"properties": map[string]interface{}{
			"osm_type":    "R",
			"osm_id":      71525,
			"osm_key":     "place",
			"osm_value":   "city",
			"name":        "Paris",
			"country":     "France",
			"countrycode": "FR",
			"state":       "Ile-de-France",
			"type":        "city",
		},
	}
}

func TestSearchPlaces(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		if r.URL.Query().Get("q") != "Paris" {
			t.Errorf("q = %q, want Paris", r.URL.Query().Get("q"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(featureCollectionJSON(parisFeature()))
	}))
	defer ts.Close()

	c := newTestClient(ts.URL+"/", ts.URL+"/reverse")
	places, err := c.SearchPlaces(context.Background(), "Paris", 5, "en")
	if err != nil {
		t.Fatal(err)
	}
	if len(places) != 1 {
		t.Fatalf("len(places) = %d, want 1", len(places))
	}
	p := places[0]
	if p.Name != "Paris" {
		t.Errorf("Name = %q, want Paris", p.Name)
	}
	if p.Type != "city" {
		t.Errorf("Type = %q, want city", p.Type)
	}
	if p.Category != "place" {
		t.Errorf("Category = %q, want place", p.Category)
	}
	if p.Country != "France" {
		t.Errorf("Country = %q, want France", p.Country)
	}
	if p.CountryCode != "FR" {
		t.Errorf("CountryCode = %q, want FR", p.CountryCode)
	}
	if p.Lat != 48.8566 {
		t.Errorf("Lat = %v, want 48.8566", p.Lat)
	}
	if p.Lon != 2.3522 {
		t.Errorf("Lon = %v, want 2.3522", p.Lon)
	}
	if p.OsmID != 71525 {
		t.Errorf("OsmID = %d, want 71525", p.OsmID)
	}
	if p.OsmType != "R" {
		t.Errorf("OsmType = %q, want R", p.OsmType)
	}
}

func TestReversePlaces(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("lat") != "48.8566" {
			t.Errorf("lat = %q, want 48.8566", r.URL.Query().Get("lat"))
		}
		if r.URL.Query().Get("lon") != "2.3522" {
			t.Errorf("lon = %q, want 2.3522", r.URL.Query().Get("lon"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(featureCollectionJSON(parisFeature()))
	}))
	defer ts.Close()

	c := newTestClient(ts.URL+"/", ts.URL)
	places, err := c.ReversePlaces(context.Background(), "48.8566", "2.3522", 5, "en")
	if err != nil {
		t.Fatal(err)
	}
	if len(places) != 1 {
		t.Fatalf("len(places) = %d, want 1", len(places))
	}
	if places[0].Name != "Paris" {
		t.Errorf("Name = %q, want Paris", places[0].Name)
	}
}

func TestNearbyPlaces(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "coffee" {
			t.Errorf("q = %q, want coffee", r.URL.Query().Get("q"))
		}
		if r.URL.Query().Get("lat") == "" {
			t.Error("lat not sent")
		}
		if r.URL.Query().Get("lon") == "" {
			t.Error("lon not sent")
		}
		w.Header().Set("Content-Type", "application/json")
		cafe := map[string]interface{}{
			"type": "Feature",
			"geometry": map[string]interface{}{
				"type":        "Point",
				"coordinates": []float64{2.352, 48.857},
			},
			"properties": map[string]interface{}{
				"osm_type":  "N",
				"osm_id":    123456,
				"osm_key":   "amenity",
				"osm_value": "cafe",
				"name":      "Cafe de Flore",
				"country":   "France",
			},
		}
		_, _ = w.Write(featureCollectionJSON(cafe))
	}))
	defer ts.Close()

	c := newTestClient(ts.URL+"/", ts.URL+"/reverse")
	places, err := c.NearbyPlaces(context.Background(), "coffee", 48.8566, 2.3522, 5, "en")
	if err != nil {
		t.Fatal(err)
	}
	if len(places) != 1 {
		t.Fatalf("len(places) = %d, want 1", len(places))
	}
	if places[0].Name != "Cafe de Flore" {
		t.Errorf("Name = %q, want Cafe de Flore", places[0].Name)
	}
	if places[0].Category != "amenity" {
		t.Errorf("Category = %q, want amenity", places[0].Category)
	}
}

func TestFeatureToPlace_EmptyName(t *testing.T) {
	f := wireFeature{}
	f.Geometry.Coordinates = []float64{1.0, 2.0}
	f.Properties.OsmValue = "restaurant"
	f.Properties.OsmKey = "amenity"
	p := featureToPlace(f)
	if p.Name != "restaurant" {
		t.Errorf("Name = %q, want restaurant (fallback to osm_value)", p.Name)
	}
	if p.Lon != 1.0 || p.Lat != 2.0 {
		t.Errorf("coords = (%v, %v), want (1.0, 2.0)", p.Lon, p.Lat)
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(featureCollectionJSON(parisFeature()))
	}))
	defer ts.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = ts.URL + "/"
	cfg.ReverseURL = ts.URL + "/reverse"
	cfg.Rate = 0
	cfg.Retries = 5
	c := NewClient(cfg)

	start := time.Now()
	places, err := c.SearchPlaces(context.Background(), "Paris", 1, "en")
	if err != nil {
		t.Fatal(err)
	}
	if len(places) == 0 {
		t.Error("expected at least one place after retries")
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

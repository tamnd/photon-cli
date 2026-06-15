package photon

import (
	"context"

	"github.com/tamnd/any-cli/kit"
)

// domain.go exposes photon as a kit Domain: a driver that a multi-domain
// host (ant) enables with a single blank import,
//
//	import _ "github.com/tamnd/photon-cli/photon"
//
// exactly as a database/sql program enables a driver with `import _
// "github.com/lib/pq"`. The init below registers it; the host then routes
// photon:// URIs to the operations Register installs. The same Domain also
// builds the standalone photon binary (see cli.NewApp).
func init() { kit.Register(Domain{}) }

// Domain is the photon driver. It carries no state; the per-run client is
// built by the factory Register hands kit.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "photon",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "photon",
			Short:  "Geocode places with Photon by Komoot.",
			Long: `photon is a command-line geocoder backed by the Photon API (photon.komoot.io).

It searches 700M+ OpenStreetMap places, buildings, roads, and POIs. No API key
required. Supports full-text forward search, reverse geocoding from coordinates,
and location-biased nearby search.`,
			Site: "https://" + Host,
			Repo: "https://github.com/tamnd/photon-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{Name: "search", Group: "read", List: true,
		Summary: "Search for places by name (forward geocoding)",
		Args:    []kit.Arg{{Name: "query", Help: "place name or address"}}}, searchPlaces)

	kit.Handle(app, kit.OpMeta{Name: "reverse", Group: "read", List: true,
		Summary: "Reverse geocode coordinates to place names",
		Args: []kit.Arg{
			{Name: "lat", Help: "latitude"},
			{Name: "lon", Help: "longitude"},
		}}, reversePlaces)

	kit.Handle(app, kit.OpMeta{Name: "nearby", Group: "read", List: true,
		Summary: "Search for places near specific coordinates",
		Args:    []kit.Arg{{Name: "query", Help: "what to search for"}}}, nearbyPlaces)
}

// newClient builds the client from the host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	dcfg := DefaultConfig()
	if cfg.UserAgent != "" {
		dcfg.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		dcfg.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		dcfg.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		dcfg.Timeout = cfg.Timeout
	}
	return NewClient(dcfg), nil
}

// --- inputs ---

type searchInput struct {
	Query  string  `kit:"arg" help:"place name or address to search"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Lang   string  `kit:"flag" help:"language (en, de, fr, it, es)"`
	Client *Client `kit:"inject"`
}

type reverseInput struct {
	Lat    string  `kit:"arg" help:"latitude"`
	Lon    string  `kit:"arg" help:"longitude"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Lang   string  `kit:"flag" help:"language (en, de, fr, it, es)"`
	Client *Client `kit:"inject"`
}

type nearbyInput struct {
	Query  string  `kit:"arg" help:"what to search for"`
	Lat    float64 `kit:"flag" help:"center latitude"`
	Lon    float64 `kit:"flag" help:"center longitude"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Lang   string  `kit:"flag" help:"language (en, de, fr, it, es)"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func searchPlaces(ctx context.Context, in searchInput, emit func(*Place) error) error {
	places, err := in.Client.SearchPlaces(ctx, in.Query, in.Limit, in.Lang)
	if err != nil {
		return err
	}
	for i := range places {
		if err := emit(&places[i]); err != nil {
			return err
		}
	}
	return nil
}

func reversePlaces(ctx context.Context, in reverseInput, emit func(*Place) error) error {
	places, err := in.Client.ReversePlaces(ctx, in.Lat, in.Lon, in.Limit, in.Lang)
	if err != nil {
		return err
	}
	for i := range places {
		if err := emit(&places[i]); err != nil {
			return err
		}
	}
	return nil
}

func nearbyPlaces(ctx context.Context, in nearbyInput, emit func(*Place) error) error {
	places, err := in.Client.NearbyPlaces(ctx, in.Query, in.Lat, in.Lon, in.Limit, in.Lang)
	if err != nil {
		return err
	}
	for i := range places {
		if err := emit(&places[i]); err != nil {
			return err
		}
	}
	return nil
}

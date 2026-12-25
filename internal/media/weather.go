package media

// Weather is an extension: POST /v1/weather, routed across weather services
// like any other capability.

import (
	"context"
	"net/http"
	"strings"

	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neorouter/internal/catalog"
	"github.com/NeoLabs-Systems/neorouter/internal/extensions"
	"github.com/NeoLabs-Systems/neorouter/internal/providers"
)

// WeatherID is the stable id on the Extensions page and API.
const WeatherID = "weather"

// WeatherExtension is weather as the extension registry knows it: offered to
// everyone unless an admin says otherwise, and each person may leave it out.
func (s *Service) WeatherExtension() *extensions.Extension {
	return &extensions.Extension{
		ID:           WeatherID,
		Scope:        extensions.Server,
		Default:      extensions.Everyone,
		Capabilities: []string{"weather"},
		KeyRoutes: func(mux *http.ServeMux) {
			mux.Handle("POST /v1/weather", s.guard(bodyJSON, s.Weather))
		},
		APIDocs: WeatherAPIDocs,
	}
}

// WeatherAPIDocs is the weather chapter of the API reference, written like the
// reference itself (internal/gateway): a section sign for a backtick.
const WeatherAPIDocs = `## Weather

### POST /v1/weather

§§§json
{"model": "auto", "location": "Berlin", "current": true, "hourly": false, "daily": true, "days": 3, "units": "metric"}
§§§

§location§ is a place name or §{"latitude": 52.52, "longitude": 13.41}§.
§days§ is 1–16 (services cap it at their own forecast length); §units§ is
§metric§ (°C, km/h, mm) or §imperial§ (°F, mph, inch). At least one of
§current§, §hourly§ and §daily§ must be true. Services: Open-Meteo (no key),
OpenWeatherMap, WeatherAPI.com, Tomorrow.io and Visual Crossing.

Returns the same shape whichever service answered; a part not asked for is §null§:

§§§json
{"object": "weather", "model": "open-meteo/open-meteo-forecast", "units": "metric",
 "location": {"name", "latitude", "longitude", "timezone"},
 "current": {"time", "temperature", "feels_like", "humidity", "wind_speed", "wind_direction", "precipitation", "condition"},
 "hourly": [{"time", "temperature", "precipitation_probability", "precipitation", "wind_speed", "condition"}],
 "daily": [{"date", "temperature_max", "temperature_min", "precipitation", "precipitation_probability", "condition", "sunrise", "sunset"}]}
§§§
`

// weatherInput is one /v1/weather request.
type weatherInput struct {
	Model    string
	Location any
	Current  bool
	Hourly   bool
	Daily    bool
	Days     int
	Units    string
}

// weatherResponse is the /v1/weather body.
type weatherResponse struct {
	Object   string `json:"object"`
	Model    string `json:"model"`
	Location any    `json:"location"`
	Units    string `json:"units"`
	Current  any    `json:"current"`
	Hourly   any    `json:"hourly"`
	Daily    any    `json:"daily"`
}

// Weather is POST /v1/weather.
func (s *Service) Weather(c *call) error {
	if s.WeatherActive != nil && !s.WeatherActive(c.r.Context(), c.key.UserID) {
		return extensions.NotActive(WeatherID)
	}
	input, err := parseWeatherInput(c.body)
	if err != nil {
		return err
	}
	redacted := 0
	if place, ok := input.Location.(string); ok {
		shielded, err := s.shieldTexts(c.key.UserID, []string{place})
		if err != nil {
			return err
		}
		if len(shielded.Texts) > 0 {
			input.Location = shielded.Texts[0]
		}
		redacted = shielded.Redacted
	}
	location, units, days := input.Location, input.Units, input.Days
	current, hourly, daily := input.Current, input.Hourly, input.Daily
	options := &RunOptions{
		Capability: "weather", Method: providers.CapWeather, RequestedModel: input.Model, Format: "weather",
		FreeOnly: c.freeOnly, Units: 1, RedactedCount: redacted,
		EstimateCost: func(entry catalog.Entry) *float64 { return unitCost(entry, "call", 1) },
		Invoke: func(ctx context.Context, attempt Attempt) (*Outcome, error) {
			service, ok := attempt.Adapter.(providers.Weatherer)
			if !ok {
				return nil, providers.NewError(providers.KindInvalidOutput, "This provider cannot report weather.", providers.ErrorOptions{})
			}
			report, err := service.Weather(ctx, providers.WeatherRequest{
				Location: location, Current: current, Hourly: hourly, Daily: daily, Days: days, Units: units,
			})
			if err != nil {
				return nil, err
			}
			return &Outcome{Value: report, Headers: report.Headers}, nil
		},
		CostOf: func(entry catalog.Entry, _ *Outcome) *float64 {
			if cost := unitCost(entry, "call", 1); cost != nil {
				return cost
			}
			return zeroCost()
		},
	}
	run, err := s.run(c, options)
	if err != nil {
		return err
	}
	report, _ := run.Outcome.Value.(*providers.WeatherReport)
	body := weatherResponse{Object: "weather", Model: run.Entry.ID, Units: units}
	if report != nil {
		body.Location = report.Location
		body.Current = report.Current
		body.Hourly = report.Hourly
		body.Daily = report.Daily
	}
	httpx.WriteJSON(c.w, http.StatusOK, body)
	return nil
}

// parseWeatherInput reads the weather schema, including the refinement that at
// least one section is asked for.
func parseWeatherInput(body any) (weatherInput, error) {
	f := newFields(body)
	in := weatherInput{Model: f.textOr("model", 0, 300, "auto")}
	in.Location = parseWeatherLocation(f)
	in.Current = f.flag("current", true)
	in.Hourly = f.flag("hourly", false)
	in.Daily = f.flag("daily", true)
	if days := f.count("days", 1, 16); days != nil {
		in.Days = int(*days)
	} else {
		in.Days = 3
	}
	in.Units = f.enumOr("units", []string{"metric", "imperial"}, "metric")
	if f.issue == nil && !in.Current && !in.Hourly && !in.Daily {
		f.fail(&issue{path: "current", message: "ask for current, hourly or daily weather", dirty: true})
	}
	if err := f.err(); err != nil {
		return weatherInput{}, err
	}
	return in, nil
}

// parseWeatherLocation is the location union: a place name, or coordinates.
func parseWeatherLocation(f *fields) any {
	value, present := f.optional("location")
	if !present {
		f.fail(&issue{path: "location", message: "Invalid input"})
		return nil
	}
	if text, ok := value.(string); ok {
		place := strings.TrimSpace(text)
		if found := textIssue("location", place, 1, 200); found != nil {
			f.fail(found)
			return nil
		}
		return place
	}
	point, ok := value.(map[string]any)
	if !ok {
		f.fail(&issue{path: "location", message: "Invalid input"})
		return nil
	}
	latitude, found := coordinate("location.latitude", point, "latitude", -90, 90)
	if found != nil {
		f.fail(found)
		return nil
	}
	longitude, found := coordinate("location.longitude", point, "longitude", -180, 180)
	if found != nil {
		f.fail(found)
		return nil
	}
	return map[string]any{"latitude": latitude, "longitude": longitude}
}

// coordinate reads one required latitude or longitude: a number in range. A
// member that is missing or not a number makes the object branch invalid for its
// type, which the union reports as its own "Invalid input".
func coordinate(path string, point map[string]any, name string, minValue, maxValue float64) (float64, *issue) {
	raw, present := point[name]
	if !present || raw == nil {
		return 0, &issue{path: "location", message: "Invalid input"}
	}
	number, ok := raw.(float64)
	if !ok {
		return 0, &issue{path: "location", message: "Invalid input"}
	}
	if found := rangeIssue(path, number, minValue, maxValue); found != nil {
		return 0, found
	}
	return number, nil
}

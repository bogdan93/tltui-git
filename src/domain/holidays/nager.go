// Package holidays fetches public holidays from the Nager.Date API.
package holidays

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// CountryRomania is the ISO 3166-1 alpha-2 code used for national holidays.
const CountryRomania = "RO"

// BaseURL is the Nager.Date API root. Overridable in tests.
var BaseURL = "https://date.nager.at/api/v3"

var httpClient = &http.Client{Timeout: 10 * time.Second}

type Holiday struct {
	Date      time.Time
	Name      string
	LocalName string
}

type nagerHoliday struct {
	Date      string `json:"date"`
	LocalName string `json:"localName"`
	Name      string `json:"name"`
	Global    bool   `json:"global"`
}

// FetchPublicHolidays returns the nationwide public holidays for a year and country.
func FetchPublicHolidays(year int, countryCode string) ([]Holiday, error) {
	url := fmt.Sprintf("%s/PublicHolidays/%d/%s", BaseURL, year, countryCode)
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", resp.Status)
	}

	var raw []nagerHoliday
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	var result []Holiday
	for _, h := range raw {
		if !h.Global {
			continue
		}
		date, err := time.Parse("2006-01-02", h.Date)
		if err != nil {
			return nil, fmt.Errorf("failed to parse date %q: %w", h.Date, err)
		}
		result = append(result, Holiday{Date: date, Name: h.Name, LocalName: h.LocalName})
	}
	return result, nil
}

// FilterByMonth keeps only holidays in the given year and month.
func FilterByMonth(hs []Holiday, year int, month time.Month) []Holiday {
	var result []Holiday
	for _, h := range hs {
		if h.Date.Year() == year && h.Date.Month() == month {
			result = append(result, h)
		}
	}
	return result
}

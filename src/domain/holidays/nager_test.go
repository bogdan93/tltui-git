package holidays

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const fixture = `[
  {"date":"2027-01-01","localName":"Anul Nou","name":"New Year's Day","global":true},
  {"date":"2027-01-02","localName":"Anul Nou","name":"New Year's Day","global":true},
  {"date":"2027-01-06","localName":"Boboteaza","name":"Epiphany","global":false},
  {"date":"2027-05-01","localName":"Ziua Muncii","name":"Labour Day","global":true}
]`

func withServer(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(handler)
	orig := BaseURL
	BaseURL = srv.URL
	t.Cleanup(func() {
		BaseURL = orig
		srv.Close()
	})
}

func TestFetchPublicHolidays(t *testing.T) {
	var gotPath string
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Write([]byte(fixture))
	})

	hs, err := FetchPublicHolidays(2027, CountryRomania)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotPath != "/PublicHolidays/2027/RO" {
		t.Errorf("got path %q", gotPath)
	}
	if len(hs) != 3 {
		t.Fatalf("expected 3 global holidays, got %d", len(hs))
	}
	if !hs[0].Date.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("got date %v", hs[0].Date)
	}
	if hs[0].LocalName != "Anul Nou" || hs[0].Name != "New Year's Day" {
		t.Errorf("got names %q / %q", hs[0].LocalName, hs[0].Name)
	}

	jan := FilterByMonth(hs, 2027, time.January)
	if len(jan) != 2 {
		t.Errorf("expected 2 January holidays, got %d", len(jan))
	}
	if len(FilterByMonth(hs, 2026, time.January)) != 0 {
		t.Error("expected no holidays for a different year")
	}
}

func TestFetchPublicHolidays_ErrorStatus(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	if _, err := FetchPublicHolidays(2027, CountryRomania); err == nil {
		t.Fatal("expected error for non-200 response")
	}
}

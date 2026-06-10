package spaceflightnow

import (
	"os"
	"strings"
	"testing"
	"time"
)

func sampleHTML() string {
	data, err := os.ReadFile("testdata/sample.html")
	if err != nil {
		panic(err)
	}
	return string(data)
}

func TestLoadFromReader(t *testing.T) {
	Reset()

	f, err := os.Open("testdata/sample.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	err = LoadFromReader(f)
	if err != nil {
		t.Fatalf("LoadFromReader() error = %v", err)
	}

	launches := GetLaunches()
	if len(launches) != 3 {
		t.Errorf("got %d launches, want 3 (filtered from 4)", len(launches))
	}

	sites := []string{launches[0].Site, launches[1].Site, launches[2].Site}
	for _, site := range sites {
		if !siteFilter.MatchString(site) {
			t.Errorf("site %q should match local filter", site)
		}
	}
}

func TestLoadFromReader_Empty(t *testing.T) {
	Reset()

	err := LoadFromReader(strings.NewReader(""))
	if err != nil {
		t.Fatalf("LoadFromReader() error = %v", err)
	}

	launches := GetLaunches()
	if len(launches) != 0 {
		t.Errorf("got %d launches, want 0", len(launches))
	}
}

func TestLoadFromReader_Fields(t *testing.T) {
	Reset()

	f, err := os.Open("testdata/sample.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	err = LoadFromReader(f)
	if err != nil {
		t.Fatal(err)
	}

	launches := GetLaunches()
	if len(launches) == 0 {
		t.Fatal("no launches parsed")
	}

	// First launch should be Starship at Cape Canaveral
	first := launches[0]
	if first.Mission != "Starship Flight 10" {
		t.Errorf("Mission = %q, want %q", first.Mission, "Starship Flight 10")
	}
	if first.Date != "Jun 15, 2026" {
		t.Errorf("Date = %q, want %q", first.Date, "Jun 15, 2026")
	}
	if first.Site != "Cape Canaveral SFS, FL" {
		t.Errorf("Site = %q, want %q", first.Site, "Cape Canaveral SFS, FL")
	}
	if first.Time != "8:00 AM EDT" {
		t.Errorf("Time = %q, want %q", first.Time, "8:00 AM EDT")
	}
	if first.Description != "SpaceX Starship test flight with booster catch attempt" {
		t.Errorf("Description = %q, want %q", first.Description, "SpaceX Starship test flight with booster catch attempt")
	}
	if first.LastUpdated != "Updated Jun 14, 2026" {
		t.Errorf("LastUpdated = %q, want %q", first.LastUpdated, "Updated Jun 14, 2026")
	}
}

func TestLoadFromReader_FilteredOut(t *testing.T) {
	Reset()

	f, err := os.Open("testdata/sample.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	err = LoadFromReader(f)
	if err != nil {
		t.Fatal(err)
	}

	launches := GetLaunches()
	for _, launch := range launches {
		if launch.Site == "Vandenberg AFB, CA" {
			t.Errorf("Vandenberg launch should be filtered out, got: %s", launch.Site)
		}
	}
}

func TestGetLaunches_AfterUpdate(t *testing.T) {
	Reset()

	// Initially empty
	if len(GetLaunches()) != 0 {
		t.Error("expected zero launches before first update")
	}

	f, err := os.Open("testdata/sample.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	err = LoadFromReader(f)
	if err != nil {
		t.Fatal(err)
	}

	if len(GetLaunches()) == 0 {
		t.Error("expected launches after LoadFromReader")
	}
}

func TestGetLastRefresh_AfterUpdate(t *testing.T) {
	Reset()

	before := time.Now().Add(-time.Hour)
	Reset()

	f, err := os.Open("testdata/sample.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	err = LoadFromReader(f)
	if err != nil {
		t.Fatal(err)
	}

	after := time.Now().Add(time.Hour)
	last := GetLastRefresh()
	if last.Before(before) || last.After(after) {
		t.Errorf("GetLastRefresh() = %v, expected within last hour", last)
	}
}

func TestGetLastRefresh_BeforeUpdate(t *testing.T) {
	Reset()

	last := GetLastRefresh()
	if !last.IsZero() {
		t.Errorf("GetLastRefresh() = %v, expected zero time before any update", last)
	}
}

func TestReset(t *testing.T) {
	f, err := os.Open("testdata/sample.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	err = LoadFromReader(f)
	if err != nil {
		t.Fatal(err)
	}

	if len(GetLaunches()) == 0 {
		t.Fatal("expected launches before reset")
	}

	Reset()

	if len(GetLaunches()) != 0 {
		t.Errorf("expected zero launches after reset, got %d", len(GetLaunches()))
	}

	last := GetLastRefresh()
	if !last.IsZero() {
		t.Errorf("expected zero time after reset, got %v", last)
	}
}

func TestReset_AllowsSubsequentUpdate(t *testing.T) {
	Reset()

	f, err := os.Open("testdata/sample.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	LoadFromReader(f)
	Reset()

	f2, err := os.Open("testdata/sample.html")
	if err != nil {
		t.Fatal(err)
	}
	defer f2.Close()

	LoadFromReader(f2)

	if len(GetLaunches()) == 0 {
		t.Error("expected launches after update following reset")
	}
}

func TestLoadFromReader_WhitespaceNormalization(t *testing.T) {
	Reset()

	html := `<div class="datename">
   <div class="launchdate">Jan 1, 2026</div>
   <div class="mission">Test    Mission</div>
</div>
<div class="missiondata">
   <span class="strong">Launch time:</span>
   12:00   PM
   <br>
   <span  class="strong">Launch site:</span>
   Canaveral
</div>
<div class="missdescrip">
   <p>Test   description</p>
   <p style="">Updated Jan 1, 2026</p>
</div>`

	err := LoadFromReader(strings.NewReader(html))
	if err != nil {
		t.Fatal(err)
	}

	launches := GetLaunches()
	if len(launches) != 1 {
		t.Fatalf("got %d launches, want 1", len(launches))
	}

	l := launches[0]
	if l.Mission != "Test Mission" {
		t.Errorf("Mission = %q, want %q", l.Mission, "Test Mission")
	}
	if l.Time != "12:00 PM" {
		t.Errorf("Time = %q, want %q", l.Time, "12:00 PM")
	}
}

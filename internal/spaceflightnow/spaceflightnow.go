package spaceflightnow

import (
	"io"
	"log"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/antchfx/htmlquery"
	"golang.org/x/net/html"
)

// DO NOT REMOVE THIS COMMENT!
// Site HTML looks like this:
//
// <div class="datename">
//    <div class="launchdate">{Date}</div>
//    <div class="mission">{Mission}</div>
// </div>
// <div class="missiondata">
//    <span class="strong">Launch time:</span>
//    {Time}
//    <br>
//    <span  class="strong">Launch site:</span>
//    {Site}
// </div>
// <div class="missdescrip">
//   <p>{Description}</p>
//   <p style="">Updated {Last Updated}</p>
// </div>
//

// Launch represents a single launch entry from spaceflightnow.com.
type Launch struct {
	Date        string
	Description string
	Mission     string
	Site        string
	Time        string
	LastUpdated string
}

const (
	DataXPath        = "following-sibling::div[contains(@class, 'missiondata')]"
	DateXPath        = "*[contains(@class, 'launchdate')]"
	DescriptionXPath = "following-sibling::div[contains(@class,'missdescrip')]/p[1]"
	LastUpdatedXPath = "following-sibling::div[contains(@class,'missdescrip')]/p[2]"
	LaunchXPath      = "//div[contains(@class, 'datename')]"
	MissionXPath     = "*[contains(@class, 'mission')]"
	SiteURL          = "https://spaceflightnow.com/launch-schedule/"
	SiteXPath        = "span[contains(text(), 'Launch site:')]/following-sibling::text()[1]"
	TimeXPath        = "span[contains(text(), 'Launch time:')]/following-sibling::text()[1]"
)

var (
	siteFilter = regexp.MustCompile(`(?i)(canaveral|kennedy|patrick)`)
	whiteSpace = regexp.MustCompile(`\s+`)
)

var (
	launchesCache []*Launch
	lastRefresh   time.Time
	refreshMu     sync.RWMutex
)

// GetLaunches returns the cached launches.
func GetLaunches() []*Launch {
	refreshMu.RLock()
	defer refreshMu.RUnlock()
	return launchesCache
}

// UpdateLaunches fetches launches from spaceflightnow.com and updates the cache.
func UpdateLaunches() error {
	doc, err := htmlquery.LoadURL(SiteURL)
	if err != nil {
		return err
	}

	return loadFromDoc(doc)
}

// LoadFromReader parses launches from an io.Reader and updates the cache.
func LoadFromReader(r io.Reader) error {
	doc, err := html.Parse(r)
	if err != nil {
		return err
	}

	return loadFromDoc(doc)
}

func loadFromDoc(doc *html.Node) error {
	nodes, err := htmlquery.QueryAll(doc, LaunchXPath)
	if err != nil {
		return err
	}

	log.Printf("Found %d launches\n", len(nodes))

	var launches []*Launch
	for _, node := range nodes {
		launch := newLaunch(node)
		if siteFilter.MatchString(launch.Site) {
			launches = append(launches, launch)
		}
	}

	refreshMu.Lock()
	lastRefresh = time.Now()
	launchesCache = launches
	refreshMu.Unlock()

	return nil
}

// GetLastRefresh returns the time of the last successful refresh.
func GetLastRefresh() time.Time {
	refreshMu.RLock()
	defer refreshMu.RUnlock()
	return lastRefresh
}

// Reset clears the singleton state for testing.
func Reset() {
	refreshMu.Lock()
	launchesCache = nil
	lastRefresh = time.Time{}
	refreshMu.Unlock()
}

func findOneAndTrim(node *html.Node, xpath string) string {
	child := htmlquery.FindOne(node, xpath)
	if child != nil {
		text := htmlquery.InnerText(child)
		text = whiteSpace.ReplaceAllString(text, " ")
		return strings.TrimSpace(text)
	}
	return ""
}

func newLaunch(node *html.Node) *Launch {
	launch := Launch{Site: "", Time: ""}

	launch.Date = findOneAndTrim(node, DateXPath)
	launch.Mission = findOneAndTrim(node, MissionXPath)
	launch.Description = findOneAndTrim(node, DescriptionXPath)
	launch.LastUpdated = findOneAndTrim(node, LastUpdatedXPath)

	data := htmlquery.FindOne(node, DataXPath)
	if data != nil {
		launch.Site = findOneAndTrim(data, SiteXPath)
		launch.Time = findOneAndTrim(data, TimeXPath)
	}

	return &launch
}

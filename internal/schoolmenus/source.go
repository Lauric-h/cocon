package schoolmenus

import (
	"fmt"
	"golang.org/x/net/html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const PageURL = "https://www.faverges-seythenex.fr/vie-scolaire/"

type Menu struct {
	Label   string
	URL     string
	Start   time.Time
	End     time.Time
	Current bool
}

func Fetch(client *http.Client, now time.Time) ([]Menu, error) {
	return fetch(client, PageURL, now)
}

func fetch(client *http.Client, pageURL string, now time.Time) ([]Menu, error) {
	request, err := http.NewRequest(http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "Cocon/1.0")

	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("page menus: statut HTTP %d", response.StatusCode)
	}

	document, err := html.Parse(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	heading := findHeading(document)
	if heading == nil || heading.Parent == nil {
		return nil, fmt.Errorf("section menus introuvable")
	}

	base, err := url.Parse(pageURL)
	if err != nil {
		return nil, err
	}
	var menus []Menu
	for sibling := heading.NextSibling; sibling != nil; sibling = sibling.NextSibling {
		if sibling.Type == html.ElementNode && sibling.Data == "h2" {
			break
		}
		collectPDFLinks(sibling, base, &menus)
	}
	if len(menus) == 0 {
		return nil, fmt.Errorf("aucun PDF de menus trouvé")
	}

	weekStart := startOfWeek(now)
	for i := range menus {
		menus[i].Current = !menus[i].Start.IsZero() && !weekStart.Before(menus[i].Start) && !weekStart.After(menus[i].End)
	}
	return menus, nil
}

func findHeading(node *html.Node) *html.Node {
	if node.Type == html.ElementNode && node.Data == "h2" && strings.Contains(normalize(text(node)), "menus des écoles et des mercredis") {
		return node
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if heading := findHeading(child); heading != nil {
			return heading
		}
	}
	return nil
}

func collectPDFLinks(node *html.Node, base *url.URL, menus *[]Menu) {
	if node.Type == html.ElementNode && node.Data == "a" {
		for _, attribute := range node.Attr {
			if attribute.Key != "href" || !strings.HasSuffix(strings.ToLower(strings.Split(attribute.Val, "?")[0]), ".pdf") {
				continue
			}
			resolved, err := base.Parse(attribute.Val)
			if err != nil {
				continue
			}
			label := strings.TrimSpace(text(node))
			start, end := parsePeriod(label)
			*menus = append(*menus, Menu{Label: label, URL: resolved.String(), Start: start, End: end})
			break
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		collectPDFLinks(child, base, menus)
	}
}

var (
	fullPeriodPattern      = regexp.MustCompile(`(?i)du\s+(\d{1,2})\s+([[:alpha:]éûàùâêîôç-]+)\s+au\s+(\d{1,2})\s+([[:alpha:]éûàùâêîôç-]+)\s+(\d{4})`)
	sameMonthPeriodPattern = regexp.MustCompile(`(?i)du\s+(\d{1,2})\s+au\s+(\d{1,2})\s+([[:alpha:]éûàùâêîôç-]+)\s+(\d{4})`)
)

func parsePeriod(label string) (time.Time, time.Time) {
	label = normalize(label)
	if matches := fullPeriodPattern.FindStringSubmatch(label); len(matches) == 6 {
		start, okStart := makeDate(matches[5], matches[2], matches[1])
		end, okEnd := makeDate(matches[5], matches[4], matches[3])
		if okStart && okEnd {
			return start, end
		}
	}
	if matches := sameMonthPeriodPattern.FindStringSubmatch(label); len(matches) == 5 {
		start, okStart := makeDate(matches[4], matches[3], matches[1])
		end, okEnd := makeDate(matches[4], matches[3], matches[2])
		if okStart && okEnd {
			return start, end
		}
	}
	return time.Time{}, time.Time{}
}

func makeDate(year, monthName, day string) (time.Time, bool) {
	months := map[string]time.Month{
		"janvier": time.January, "février": time.February, "mars": time.March,
		"avril": time.April, "mai": time.May, "juin": time.June,
		"juillet": time.July, "août": time.August, "septembre": time.September,
		"octobre": time.October, "novembre": time.November, "décembre": time.December,
	}
	month, ok := months[monthName]
	if !ok {
		return time.Time{}, false
	}
	var y, d int
	if _, err := fmt.Sscanf(year, "%d", &y); err != nil {
		return time.Time{}, false
	}
	if _, err := fmt.Sscanf(day, "%d", &d); err != nil {
		return time.Time{}, false
	}
	return time.Date(y, month, d, 0, 0, 0, 0, time.Local), true
}

func normalize(value string) string {
	return strings.Join(strings.Fields(strings.ToLower(value)), " ")
}

func text(node *html.Node) string {
	if node.Type == html.TextNode {
		return node.Data
	}
	var parts []string
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		parts = append(parts, text(child))
	}
	return strings.Join(parts, " ")
}

func startOfWeek(date time.Time) time.Time {
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	daysSinceMonday := (int(date.Weekday()) + 6) % 7
	return date.AddDate(0, 0, -daysSinceMonday)
}

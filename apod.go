package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"github.com/tidwall/gjson"
)

type APOD struct {
	Date        string `json:"date"`
	Source      string `json:"source"`
	Title       string `json:"title"`
	Credit      string `json:"credit"`
	CopyRight   string `json:"copyright"`
	Explanation string `json:"explanation"`
	ImageURL    string `json:"hdurl"`
}

// fetchLatestAPOD fetches the latest Astronomy Picture of the Day from NASA's API
func fetchLatestAPOD(apiKey string) APOD {
	return fetchAPOD(apiKey, time.Now().Format("2006-01-02"))
}

// fetchLatestAPOD fetches the Astronomy Picture of the Day data from NASA's API
// date is the date of data to fetch in 'YYYY-MM-DD' format
func fetchAPOD(apiKey, date string) APOD {
	if _, err := time.Parse("2006-01-02", date); err != nil {
		log.Err.Fatalf("invalid date %q: expected format YYYY-MM-DD", date)
	}
	url := fmt.Sprintf(
		"https://science.nasa.gov/wp-json/wp/v2/apod-basic?api_key=%s&date=%s&per_page=1",
		apiKey,
		date,
	)

	resp, err := http.DefaultClient.Get(url)
	if err != nil {
		log.Err.Panic(err)
	}
	defer resp.Body.Close()

	data := string(must.Eval(io.ReadAll(resp.Body)))

	return APOD{
		Source:   gjson.Get(data, "0.permalink").String(),
		Date:     gjson.Get(data, "0.date").String(),
		Title:    gjson.Get(data, "0.title").String(),
		ImageURL: gjson.Get(data, "0.hdurl").String(),
		Credit:   htmlToText(gjson.Get(data, "0.credit").String()),
		Explanation: normalizeExplanation(
			htmlToText(gjson.Get(data, "0.explanation").String()),
		),
		CopyRight: getCopyRightURL(gjson.Get(data, "0.copyright").String()),
	}
}

// normalizeExplanation removes the "Explanation: " prefix and trims
// everything from "Tomorrow:" onward, including leading/trailing whitespace.
func normalizeExplanation(data string) string {
	// Remove the "Explanation: " prefix (only the first occurrence).
	data = strings.Replace(data, "Explanation: ", "", 1)

	// Remove "Tomorrow:" and everything that follows it.
	re := regexp.MustCompile(`Tomorrow's picture:.*$`)
	result := strings.TrimSpace(re.ReplaceAllString(data, ""))

	// // todo need to add this somewhere else when i add other platforms like instagram
	// result += ". Subscribe to DailyAstro for tommorow's insightful update."

	return result
}

func (a APOD) CreateDescription() string {
	return fmt.Sprintf("%s\ncredit: %s\ncopyright: %s\nsource: %s", a.Explanation, a.Credit, a.CopyRight, a.Source)
}

// DownloadImage downdloads the image from the given URL and saves it to the specified path
func (a APOD) DownloadImage(path string) {
	resp, err := http.Get(a.ImageURL)
	if err != nil {
		log.Err.Panic(err)
	}
	defer resp.Body.Close()

	data := must.Eval(io.ReadAll(resp.Body))
	file.MustWrite(path, data)
}

func getCopyRightURL(data string) string {
	return getAnchorHrefLinks(data)[0]
}

func getAnchorHrefLinks(data string) []string {
	var hrefs []string

	doc := must.Eval(
		goquery.NewDocumentFromReader(strings.NewReader(data)),
	)

	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		if href, exists := s.Attr("href"); exists {
			hrefs = append(hrefs, href)
		}
	})

	return hrefs
}

func htmlToText(data string) string {
	return must.Eval(
		goquery.NewDocumentFromReader(strings.NewReader(data)),
	).Text()
}

func (a APOD) InstaCaption() string {
	return a.CreateDescription() + "\n\n" + a.InstagramTags()
}

func (a APOD) InstagramTags() string {
	var s bytes.Buffer
	for _, tag := range a.Tags() {
		s.WriteByte('#')
		s.WriteString(tag)
		s.WriteByte(' ')
	}
	return s.String()
}

// todo: use LLM inference to generate tags from explanation
func (a APOD) Tags() []string {
	return []string{
		"space",
		"universe",
		"outer space",
		"astronomy",
		"galaxy",
		"milky way",
		"planets",
		"solar system",
		"black hole",
		"neutron star",
		"supernova",
		"stars",
		"space exploration",
		"NASA",
		"ISRO",
		"science",
		"astrophysics",
		"mysteries of the universe",
		"facts about space",
		"amazing space facts",
		"universe facts",
		"cosmic mysteries",
		"deep space",
		"alien life",
		"observable universe",
		"big bang theory",
		"space documentary",
		"astronomy facts",
		"science facts",
		"space discovery",
	}
}

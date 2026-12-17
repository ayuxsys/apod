package main

import (
	"fmt"
	"io"
	"net/http"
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
	Title       string `json:"title"`
	Credit      string `json:"credit"`
	CopyRight   string `json:"copyright"`
	Explanation string `json:"explanation"`
	ImageURL    string `json:"hdurl"`
}

// fetchLatestAPOD fetches the latest Astronomy Picture of the Day from NASA's API
func fetchLatestAPOD(apiKey string) APOD {
	url := fmt.Sprintf(
		"https://science.nasa.gov/wp-json/wp/v2/apod-basic?api_key=%s&date=%s",
		apiKey,
		time.Now().Format("2006-01-02"),
	)

	resp, err := http.DefaultClient.Get(url)
	if err != nil {
		log.Err.Fatal(err)
	}
	defer resp.Body.Close()

	data := string(must.Eval(io.ReadAll(resp.Body)))

	return APOD{
		Date:     gjson.Get(data, "0.date").String(),
		Title:    gjson.Get(data, "0.title").String(),
		ImageURL: gjson.Get(data, "0.hdurl").String(),
		Credit:   htmlToText(gjson.Get(data, "0.credit").String()),
		Explanation: strings.Replace(
			htmlToText(gjson.Get(data, "0.explanation").String()),
			"Explanation: ", "", 1),
		CopyRight: getCopyRightURL(gjson.Get(data, "0.copyright").String()),
	}
}

func (a APOD) CreateDescription() string {
	return fmt.Sprintf("%s\n credit: %s\n copyright: %s", a.Explanation, a.Credit, a.CopyRight)
}

// DownloadImage downdloads the image from the given URL and saves it to the specified path
func (a APOD) DownloadImage(path string) {
	resp, err := http.Get(a.ImageURL)
	if err != nil {
		log.Err.Fatal(err)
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

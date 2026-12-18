package main

import (
	"encoding/json"
	"testing"

	"github.com/ayuxsys/pkg/must"
)

func TestIG(t *testing.T) {
	apod := APOD{}
	apod.Explanation = "mock explanation."
	t.Logf("tags=%q", apod.InstagramTags())
	t.Logf("caption=%q", apod.InstaCaption())
}

func TestFetchAPOD(t *testing.T) {
	data := fetchAPOD("unknown", "2026-12-16")
	t.Log(string(
		must.Eval(
			json.MarshalIndent(
				data, "", " ",
			),
		)),
	)
}

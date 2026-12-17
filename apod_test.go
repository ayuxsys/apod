package main

import (
	"encoding/json"
	"testing"

	"github.com/ayuxsys/pkg/must"
)

func TestFetchLatestAPOD(t *testing.T) {
	data := fetchLatestAPOD("unknown")
	t.Log(string(
		must.Eval(
			json.MarshalIndent(
				data, "", " ",
			),
		)),
	)
}

package main

import (
	"encoding/json"
	"testing"

	"github.com/ayuxsys/pkg/must"
)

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

package main

import (
	"os"

	"github.com/joho/godotenv"
)

var (
	nasaAPIKey      string
	cfwAccountID    string
	cfwAPIKey       string
	ytCredsJSONFile string
)

func init() {
	if err := godotenv.Load(".env"); err != nil {
		panic(err)
	}

	nasaAPIKey = os.Getenv("NASA_API_KEY")
	cfwAccountID = os.Getenv("CFW_ACCOUNT_ID")
	cfwAPIKey = os.Getenv("CFW_API_KEY")
	ytCredsJSONFile = os.Getenv("YOUTUBE_OAUTH_CREDS")
}

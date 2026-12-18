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
	postgresURL     string
)

func init() {
	if err := godotenv.Load(".env"); err != nil {
		panic(err)
	}

	postgresURL = os.Getenv("DB_URL")
	nasaAPIKey = os.Getenv("NASA_API_KEY")
	cfwAccountID = os.Getenv("CFW_ACCOUNT_ID")
	cfwAPIKey = os.Getenv("CFW_API_KEY")
	ytCredsJSONFile = os.Getenv("YOUTUBE_OAUTH_CREDS")
}

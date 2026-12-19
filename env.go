package main

import (
	"os"
	"strconv"

	"github.com/ayuxsys/pkg/must"
	"github.com/joho/godotenv"
)

var (
	nasaAPIKey       string
	cfwAccountID     string
	cfwAPIKey        string
	googleOAuthCreds string
	instaAPIKey      string
	instaAccID       int
	uploadYouTube    bool
	uploadDrive      bool
	uploadInsta      bool
	postgresURL      string
)

func initEnv() {
	if err := godotenv.Load(".env"); err != nil {
		panic(err)
	}

	postgresURL = os.Getenv("DB_URL")
	nasaAPIKey = os.Getenv("NASA_API_KEY")
	cfwAccountID = os.Getenv("CFW_ACCOUNT_ID")
	cfwAPIKey = os.Getenv("CFW_API_KEY")
	googleOAuthCreds = os.Getenv("GOOGLE_0AUTH_CREDS")
	instaAPIKey = os.Getenv("INSTA_API_KEY")
	instaAccID = loadIntEnv("INSTA_ACC_ID")
	uploadYouTube = loadBoolEnv("YOUTUBE")
	uploadDrive = loadBoolEnv("DRIVE")
	uploadInsta = loadBoolEnv("INSTA")
}

func loadIntEnv(key string) int {
	return must.Eval(strconv.Atoi(os.Getenv(key)))
}

func loadBoolEnv(key string) bool {
	return must.Eval(strconv.Atoi(os.Getenv(key))) != 0
}

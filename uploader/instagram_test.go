package uploader

import (
	"os"
	"strconv"
	"testing"

	"github.com/ayuxsys/pkg/must"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

func TestUploadInstagram(t *testing.T) {
	_ = godotenv.Load("../.env")
	ig := Instagram{
		AccountID: must.Eval(strconv.Atoi(os.Getenv("INSTA_ACC_ID"))),
		ApiKey:    os.Getenv("INSTA_API_KEY"),
	}

	err := ig.Upload("https://drive.google.com/uc?export=download&id=13h0-HFrli2CoWcazgTTpHGkB2het2Zlx", "sun")
	require.NoError(t, err)
}

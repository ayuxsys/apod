# APOD

**Automated Astronomy Picture of the Day video generator.**

APOD fetches NASA's Astronomy Picture of the Day (APOD), turns its
explanation into narrated audio, generates subtitles, and combines the
image, audio, and subtitles into a vertical MP4 video.

It uses Cloudflare Workers AI for text-to-speech and speech recognition,
and FFmpeg for video composition. The resulting video can be uploaded to
YouTube, Google Drive, and Instagram Reels, with optional storage in
PostgreSQL.

## Live implementation

This project is used in production to publish daily astronomy videos. A
cron job runs the pipeline automatically, and the generated videos are
uploaded to the [Daily Astro YouTube
channel](https://www.youtube.com/@DailyAstro-w1y).

## Features

-   **NASA APOD integration** -- Fetches daily astronomy images,
    descriptions, credits, and metadata.
-   **AI narration** -- Generates speech with Deepgram Aura 2 through
    Cloudflare Workers AI.
-   **Automatic subtitles** -- Transcribes generated audio into WebVTT
    subtitles with Whisper Large V3 Turbo through Cloudflare Workers AI.
-   **Vertical video generation** -- Uses FFmpeg to create 1080 × 1920
    videos with embedded subtitles.
-   **Multi-platform publishing** -- Includes integrations for YouTube,
    Google Drive, and Instagram Reels.
-   **Optional database storage** -- Stores generated video data in
    PostgreSQL.
-   **Google OAuth 2.0** -- Persists authorization tokens and uses an
    OAuth token source that can refresh expired tokens.
-   **Configurable output** -- Supports custom temporary directories,
    output filenames, request timeouts, and temporary-file cleanup.

## Usage

The application loads configuration from `.env` in the working
directory. Start by copying the [`.env_tmp` example](.env_tmp) and
filling in the credentials for the services you want to use:

``` sh
cp .env_tmp .env
```

On Windows PowerShell:

``` powershell
Copy-Item .env_tmp .env
```

Set the NASA API key, Cloudflare account ID and API key, and the Google
OAuth credentials path in `.env`. Set the upload toggles (`YOUTUBE`,
`DRIVE`, and `INSTA`) to `1` to enable a destination or `0` to disable
it. Keep the other required values in the file as shown in `.env_tmp`.

Install [Go](https://go.dev/dl/) and [FFmpeg](https://ffmpeg.org/); the
`ffmpeg` executable must be available on your `PATH`. Then run from the
repository root:

``` sh
go run .
```

Or build once and run the binary:

``` sh
go build -o apod .
./apod
```

By default, the generated video is written to `apod-<timestamp>.mp4` in
the current directory. The command also accepts these flags:

  ---------------------------------------------------------------------
  Flag                               Description
  ---------------------------------- ----------------------------------
  `-d`, `--tmp-dir`                  Directory for temporary files
                                     (defaults to the system temporary
                                     directory).

  `-c`, `--clean`                    Remove temporary files after video
                                     generation.

  `-o`, `--video`                    Output video path (defaults to
                                     `apod-*.mp4`; `*` is replaced with
                                     a timestamp).

  `-t`, `--timeout`                  HTTP request timeout in seconds
                                     (defaults to `30`).
  ---------------------------------------------------------------------

For example, to use a dedicated temporary directory, clean up
intermediate files, and increase the request timeout:

``` sh
./apod --tmp-dir /tmp/apod --clean --timeout 60
```

For cron jobs, run the command with the repository as its working
directory so it can find `.env`:

``` cron
0 8 * * * cd /path/to/apod && ./apod --clean
```

## Processing pipeline

1.  Fetch the current day's APOD metadata and image.
2.  Send the explanation to Cloudflare Workers AI for text-to-speech.
3.  Send the generated audio to Whisper for WebVTT transcription.
4.  Use FFmpeg to combine the image, narration, and subtitles into a
    vertical MP4.
5.  Upload the result to the configured destinations.

## Interesting implementation techniques

### Interface-based AI abstraction

[`llm/llm.go`](llm/llm.go) defines a `Model` interface for
text-to-speech and speech-to-subtitles operations. The `Transcribe`
function works against that interface rather than a concrete provider,
keeping the orchestration code separate from the implementation.

This makes it possible to introduce another provider without changing
the transcription workflow.

Related reading: [Go interfaces](https://go.dev/tour/methods/9).

### Labelled loops for polling

[`uploader/instagram.go`](uploader/instagram.go) uses a labelled `for`
loop to poll Instagram's publishing endpoint until the media container
is ready. `break poll` exits the labelled loop when publishing succeeds.

Related reading: [Go specification -- Break
statements](https://go.dev/ref/spec#Break_statements).

### OAuth token persistence and refresh

[`uploader/gapis.go`](uploader/gapis.go) loads a previously saved Google
OAuth token or starts an authorization-code flow when no token exists.
It saves the token with filesystem permissions set to `0600` and returns
an OAuth token source that handles token refresh.

Related reading:
[golang.org/x/oauth2](https://pkg.go.dev/golang.org/x/oauth2).

### Reader-based upload abstraction

[`uploader/types.go`](uploader/types.go) represents upload content with
`io.Reader`, rather than requiring every uploader to accept a byte
slice. This allows callers to pass files and other streaming readers
through a shared upload type.

The Google Drive integration also configures chunked media uploads.

Related reading: [Go `io.Reader`](https://pkg.go.dev/io#Reader).

### External process orchestration

[`output.go`](output.go) delegates media processing to the FFmpeg
executable. It builds the command arguments in Go and uses FFmpeg
filters to scale and pad the image, preserve the target aspect ratio,
and render subtitles.

The FFmpeg settings are deliberately kept lightweight so video
generation can run as a scheduled cron job on a small server. The
workflow has been tested on a Google Cloud instance with 1 GB RAM and 2
vCPUs, as well as an Oracle Cloud instance with 1 GB RAM and 1 vCPU.

Related reading: [FFmpeg filters
documentation](https://ffmpeg.org/ffmpeg-filters.html).

### Selective JSON parsing

The project uses GJSON to extract fields from API responses without
defining a Go struct for every response shape. This is useful when an
integration only needs a small number of fields from a larger JSON
document.

Project: [tidwall/gjson](https://github.com/tidwall/gjson).

### HTML parsing with GoQuery

[`apod.go`](apod.go) uses GoQuery to extract links and convert HTML
fragments into text. It provides a jQuery-like API for traversing parsed
HTML, avoiding fragile regular-expression-based HTML parsing.

Project: [PuerkitoBio/goquery](https://github.com/PuerkitoBio/goquery).

### Declarative database migrations

[`uploader/postgres.go`](uploader/postgres.go) uses GORM's `AutoMigrate`
to create or update the table schema from the `PGVideo` model. The video
bytes are stored in PostgreSQL using the `bytea` type.

Related reading: [GORM migrations](https://gorm.io/docs/migration.html).

### Reproducible release configuration

[`.goreleaser.yaml`](.goreleaser.yaml) describes Linux and Windows AMD64
builds, archive naming, checksum generation, changelog filtering, and
GitHub release publishing.

Related reading: [GoReleaser documentation](https://goreleaser.com/).

## Technologies and libraries

### External services and tools

  ------------------------------------------------------------------------------------------------------
  Technology                                                                            Role
  ------------------------------------------------------------------------------------- ----------------
  [NASA APOD](https://apod.nasa.gov/apod/astropix.html)                                 Astronomy
                                                                                        content source

  [Cloudflare Workers AI](https://developers.cloudflare.com/workers-ai/)                Hosts the AI
                                                                                        inference
                                                                                        endpoints

  [Deepgram Aura 2](https://developers.deepgram.com/docs/text-to-speech)                Text-to-speech
                                                                                        model used
                                                                                        through Workers
                                                                                        AI

  [Whisper Large V3                                                                     Speech
  Turbo](https://developers.cloudflare.com/workers-ai/models/whisper-large-v3-turbo/)   recognition
                                                                                        model used
                                                                                        through Workers
                                                                                        AI

  [FFmpeg](https://ffmpeg.org/)                                                         Audio/video
                                                                                        processing and
                                                                                        subtitle
                                                                                        rendering

  [Google Drive API](https://developers.google.com/drive/api/guides/about-sdk)          File uploads

  [YouTube Data API](https://developers.google.com/youtube/v3)                          Video uploads

  [Instagram Graph API](https://developers.facebook.com/docs/instagram-platform/)       Reels publishing

  [PostgreSQL](https://www.postgresql.org/)                                             Optional video
                                                                                        storage

  [Box API](https://developer.box.com/)                                                 Box upload
                                                                                        implementation
  ------------------------------------------------------------------------------------------------------

### Go dependencies

  ------------------------------------------------------------------------------------
  Library                                                         Role
  --------------------------------------------------------------- --------------------
  [GoQuery](https://github.com/PuerkitoBio/goquery)               HTML parsing and DOM
                                                                  traversal

  [GJSON](https://github.com/tidwall/gjson)                       JSON path extraction

  [golang.org/x/oauth2](https://pkg.go.dev/golang.org/x/oauth2)   OAuth 2.0 flows and
                                                                  token sources

  [Google API Go                                                  Google Drive and
  Client](https://github.com/googleapis/google-api-go-client)     YouTube API clients

  [GORM](https://gorm.io/)                                        ORM and database
                                                                  migrations

  [godotenv](https://github.com/joho/godotenv)                    Loading environment
                                                                  variables from
                                                                  `.env`

  [pflag](https://github.com/spf13/pflag)                         Command-line flag
                                                                  parsing

  [Testify](https://github.com/stretchr/testify)                  Test assertions

  [ayuxsys/pkg](https://github.com/ayuxsys/pkg)                   Shared logging,
                                                                  file, shell, and
                                                                  error-handling
                                                                  utilities
  ------------------------------------------------------------------------------------

## Project structure

``` text
.
├── llm/
├── uploader/
├── .env_tmp
├── .gitignore
├── .goreleaser.yaml
├── apod.go
├── apod_test.go
├── env.go
├── go.mod
├── main.go
├── output.go
├── README.md
└── upload.go
```

-   **`llm/`** -- Defines the AI model interface and the Cloudflare
    Workers AI implementation.
-   **`uploader/`** -- Contains upload integrations for Box, Google
    Drive, Instagram, YouTube, and PostgreSQL, along with shared upload
    types and Google OAuth helpers.

Media files are generated at runtime; the repository does not contain
dedicated image, font, or static-asset directories.

## Releases

The project uses [GoReleaser](https://goreleaser.com/) to build and
publish GitHub releases. The current configuration targets Linux/AMD64
and Windows/AMD64 and generates a checksum file for release artifacts.

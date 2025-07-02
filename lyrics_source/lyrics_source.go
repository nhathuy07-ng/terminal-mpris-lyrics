package lyricssource

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/env25/mpdlrc/lrc"
	fastshot "github.com/opus-domini/fast-shot"
)

type LrcLibEntry []struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	TrackName    string `json:"trackName"`
	ArtistName   string `json:"artistName"`
	AlbumName    string `json:"albumName"`
	Duration     int    `json:"duration"`
	Instrumental bool   `json:"instrumental"`
	PlainLyrics  string `json:"plainLyrics"`
	SyncedLyrics string `json:"syncedLyrics"`
}

type Lyrics struct {
	TrackName  string
	ArtistName string
	RawLyrics  []string
	Lyrics     []lrc.Text
	Timestamps []lrc.Duration
	Synced     bool
}

var (
	remove_braces *regexp.Regexp
)

func init() {
	remove_braces = regexp.MustCompile(`[\{\[][^}\]]*[\}\]]`)
}

// Valid sources: lrclib, local
// TODO: Introduce more sources here
func GetLyrics(source string, artist string, title string) []Lyrics {
	if source == "lrclib" {
		return getFromLrcLib(artist, title)
	} else if source == "local" {
		// TODO: Implement fetching .LRC file from song files or specified on-device source
		return nil
	} else {
		// return nil if no source is specified
		return nil
	}
}

func SaveLyrics(artist string, title string) {

}

func saveToCache(lyrics Lyrics) {

}

func getFromLrcLib(artist string, title string) []Lyrics {
	var parsed_lyrics []Lyrics
	client := fastshot.NewClient("https://lrclib.org").Build()
	request := client.GET("/api/search")
	// TODO: Handle cached entries here if caching is enabled

	// TODO: Strict track search (for tracks with proper title/artist labeling)

	// Loose querying - for music videos, remixes, etc. (maybe lacking metadata)
	query := fmt.Sprintf("%s - %s", artist, title)
	broad_query := remove_braces.ReplaceAllString(title, "")

	resp, err := request.Query().SetParam("q", query).Send()

	lyrics_ready := true

	if err != nil || !resp.Status().Is2xxSuccessful() {
		lyrics_ready = false
	} else {
		data_bytes, _ := resp.Body().AsBytes()
		var data_lyrics LrcLibEntry
		err := json.Unmarshal(data_bytes, &data_lyrics)

		if err != nil || len(data_lyrics) == 0 {
			lyrics_ready = false
		} else {
			// Start processing syncedLyrics entries from all sources here and return early
			for _, d := range data_lyrics {
				if len(d.SyncedLyrics) != 0 {
					var this_lrc Lyrics
					this_lrc.Timestamps, this_lrc.Lyrics, err = lrc.ParseString(d.SyncedLyrics)
					// this_lrc.RawLyrics = strings.Split(d.PlainLyrics, "\n")
					this_lrc.Synced = true
					parsed_lyrics = append(parsed_lyrics, this_lrc)
				} else {
					var this_lrc Lyrics
					this_lrc.Synced = false
					this_lrc.RawLyrics = strings.Split(d.PlainLyrics, "\n")
					parsed_lyrics = append(parsed_lyrics, this_lrc)
				}
			}
		}
	}

	if !lyrics_ready {
		// Try again, with broader search term
		resp, err := request.Query().SetParam("q", broad_query).Send()
		if err != nil || !resp.Status().Is2xxSuccessful() {
			lyrics_ready = false
		} else {
			data_bytes, _ := resp.Body().AsBytes()
			var data_lyrics LrcLibEntry
			err := json.Unmarshal(data_bytes, &data_lyrics)

			if err != nil || len(data_lyrics) == 0 {
				// No data - Return early
				return nil
			} else {
				// Start processing syncedLyrics entries from all sources here and return early
				for _, d := range data_lyrics {
					if len(d.SyncedLyrics) != 0 {
						var this_lrc Lyrics
						this_lrc.Timestamps, this_lrc.Lyrics, err = lrc.ParseString(d.SyncedLyrics)
						// this_lrc.RawLyrics = strings.Split(d.PlainLyrics, "\n")
						this_lrc.Synced = true
						parsed_lyrics = append(parsed_lyrics, this_lrc)
					} else {
						var this_lrc Lyrics
						this_lrc.Synced = false
						this_lrc.RawLyrics = strings.Split(d.PlainLyrics, "\n")
						parsed_lyrics = append(parsed_lyrics, this_lrc)
					}
				}
			}
		}
	}

	client.GET("")

	// res, err := http.Get("")
	return nil
}

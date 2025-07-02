package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"

	mpris "github.com/Pauloo27/go-mpris"
	term "github.com/buger/goterm"

	"time"

	"github.com/godbus/dbus/v5"
)

type Lyrics []struct {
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

func main() {

	lyrics_found := false
	line_index := 0

	conn, err := dbus.SessionBus()

	remove_braces := regexp.MustCompile(`[\{\[][^}\]]*[\}\]]`)

	if err != nil {
		panic(err)
	}

	names, err := mpris.List(conn)

	term.Clear()
	term.MoveCursor(1, 1)
	term.Print("Waiting for players...")
	term.Flush()
	for len(names) == 0 {
		names, err = mpris.List(conn)
	}
	term.Clear()

	if err != nil {
		panic(err)
	}

	player := mpris.New(conn, names[0])

	// var syncedLyrics map[int]string = map[int]string{}
	var syncedLyrics [][]string
	var timestamps [][]float64
	var artist string
	var title string
	var num_of_sources int
	var current_source int
	var result_available bool
	// var alt_search_term bool
	search_string := ""
	cur_lyrics := ""

	term.Clear()

	for {
		data, err := player.GetMetadata()

		if err != nil {
			continue
		}

		artist = strings.Join(data["xesam:artist"].Value().([]string), ", ")
		title = data["xesam:title"].Value().(string)

		// title = remove_braces.ReplaceAllString(title, "")

		if fmt.Sprintf("%s - %s", artist, title) != search_string {

			current_source = 0
			num_of_sources = 0
			term.Clear()
			term.MoveCursor(1, 1)
			term.Print(search_string)
			term.MoveCursor(1, 2)
			term.Println("Finding lyrics for this song...")
			term.Flush()

			line_index = -1

			lyrics_found = false
			result_available = false
			// alt_search_term = false

			search_string = fmt.Sprintf("%s - %s", artist, title)

			if search_string == " - " {
				continue
			}

			res, err := http.Get(fmt.Sprintf("https://lrclib.net/api/search?q=%s", url.QueryEscape(strings.ToLower(search_string))))

			// Check if lyrics array is empty

			body, _ := io.ReadAll(res.Body)
			res.Body = io.NopCloser(bytes.NewReader(body))
			var lyrics Lyrics
			json.Unmarshal(body, &lyrics)

			empty_return := len(lyrics) == 0
			// res.Body.Close()
			// empty_return := false

			if err != nil || res.StatusCode == 404 || empty_return {

				// try again, broader search, just title
				broad_query := url.QueryEscape(strings.ToLower(remove_braces.ReplaceAllString(title, "")))
				res, err = http.Get(fmt.Sprintf("https://lrclib.net/api/search?q=%s", broad_query))

				// alt_search_term = true
				// Check if lyrics array is empty

				body, _ := io.ReadAll(res.Body)
				res.Body = io.NopCloser(bytes.NewReader(body))
				var lyrics Lyrics
				json.Unmarshal(body, &lyrics)

				empty_return := len(lyrics) == 0

				if res.StatusCode == 404 || err != nil || empty_return {
					term.MoveCursor(1, 2)
					term.Printf("Cannot find lyrics for this track. %s\n", err)
					result_available = false
				} else {

					// No need to check for empty returns here, done already in the parsing stage

					result_available = true
				}

			} else {
				result_available = true
			}

			if result_available {
				var lyrics Lyrics

				body, _ := io.ReadAll(res.Body)

				file, _ := os.Create("log.txt")
				file.WriteString(res.Request.URL.RawQuery)
				file.WriteString("\n")
				file.Write(body)
				file.Close()

				res.Body.Close()

				json.Unmarshal(body, &lyrics)

				if len(lyrics) == 0 {
					continue
				} else {
					syncedLyrics = make([][]string, 0)
					timestamps = make([][]float64, 0)

					cur_lyrics = "[music]"

					if len(lyrics) == 0 {
						lyrics_found = false
						continue
					}

					for i, source := range lyrics {
						syncedLyrics = append(syncedLyrics, make([]string, 0))
						timestamps = append(timestamps, make([]float64, 0))

						syncedLyrics[i] = append(syncedLyrics[i], "[music]")
						timestamps[i] = append(timestamps[i], 0)

						if len(strings.Trim(source.SyncedLyrics, " ")) == 0 {
							continue
						}

						for _, v := range strings.Split(source.SyncedLyrics, "\n") {

							if strings.Index(v, "[") == -1 || strings.Index(v, "]") == -1 {
								continue
							}

							// syncedLyrics[i] = append(syncedLyrics[i], "[music]")
							// timestamps[i] = append(timestamps[i], 0)

							mins, _ := strconv.Atoi(v[1:3])

							// timestamp_raw :=  v[strings.Index(v, "["):strings.Index(v, "]")+1]

							secs, _ := strconv.Atoi(v[4:6])
							csecs, _ := strconv.Atoi(v[7:9])

							timestamp := float64(mins*60) + float64(secs) + float64(csecs/10)/float64(10)

							if len(strings.TrimSpace(v[10:])) != 0 {
								syncedLyrics[i] = append(syncedLyrics[i], v[10:])
							} else {
								syncedLyrics[i] = append(syncedLyrics[i], " [music]")
							}

							timestamps[i] = append(timestamps[i], timestamp)
						}

						// Add padding to the list to prevent index error

						syncedLyrics[i] = append(syncedLyrics[i], " ")
						song_length, _ := player.GetLength()
						timestamps[i] = append(timestamps[i], song_length+float64(10))

						lyrics_found = true
						num_of_sources++
					}
				}

			}

		}

		cur_pos, err := player.GetPosition()
		song_length, err := player.GetLength()
		if err != nil {
			song_length = math.Inf(1)
		}
		// term.Println(search_string)?

		if lyrics_found {
			term.Clear()
			term.MoveCursor(1, 1)
			term.Println(fmt.Sprintf("%s [%.1f/%.1f, source %d/%d]", title, cur_pos, song_length, current_source+1, num_of_sources))
			if cur_pos >= timestamps[current_source][line_index+1] && line_index < len(syncedLyrics)-1 {
				line_index += 1
				cur_lyrics = syncedLyrics[current_source][line_index]
			}

			if line_index >= 1 {
				term.MoveCursor(1, 3)
				term.Print("\033[90m")
				term.Print(syncedLyrics[current_source][line_index-1])
				term.Println("\033[0m")
			}
			term.MoveCursor(1, 4)
			// term.Printf(`[%02f]`, math.RoundToEven(cur_pos*10)/10)
			term.Print(term.Color(term.Bold(">"), term.YELLOW))

			term.Println(term.Color(term.Bold(cur_lyrics), term.YELLOW))

			term_y := 5
			for i := line_index + 1; i <= (len(syncedLyrics[current_source]) - 1); i++ {
				term.MoveCursor(1, term_y)
				// term.Highlight(syncedLyrics[current_source][i], "", 0)
				term.Print("\033[90m")
				term.Print(syncedLyrics[current_source][i])
				term.Println("\033[0m")

				term_y += 1

				if term_y >= term.Height() {
					break
				}

			}

			term.Flush()
		} else if search_string != " - " {
			term.Clear()
			term.MoveCursor(1, 1)
			term.Print(search_string)
			term.MoveCursor(1, 2)

			term.Println(term.Color("can't find lyrics for this song", term.RED))
			// term.Println(result_available, alt_search_term)
			term.Flush()

		} else {
			term.Clear()
			term.MoveCursor(1, 1)
			term.Println("Switching track...")
			term.Flush()
		}
		time.Sleep(20 * time.Millisecond)
	}

}

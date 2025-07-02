//go:build linux

package nowplaying

import (
	"log"

	"strings"

	"math"

	"github.com/Pauloo27/go-mpris"
	"github.com/godbus/dbus/v5"
)

var (
	conn   dbus.Conn
	names  []string
	player *mpris.Player
)

func Initialize() {
	conn, err := dbus.SessionBus()
	if err != nil {
		panic(err)
	}
	names, err := mpris.List(conn)
	if err != nil {
		panic(err)
	}
	if len(names) == 0 {
		log.Fatal("No player found")
	}

	name := names[0]
	player = mpris.New(conn, name)
}

func GetNowPlayingTrack() NowPlayingTrack {

	data, err := player.GetMetadata()

	if err != nil {
		panic(err)
	}

	var nowplaying NowPlayingTrack
	nowplaying.artist = strings.Join(data["xesam:artist"].Value().([]string), ", ")
	nowplaying.title = data["xesam:title"].Value().(string)

	return nowplaying

}

// Returns progress, length.
// Default: progress - 0, length - Inf
func GetTrackProgress() (float64, float64) {

	l, err_l := player.GetLength()

	p, err_p := player.GetPosition()
	if err_l != nil {
		l = math.Inf(1)
	}

	if err_p != nil {
		p = 0
	}

	return p, l

}

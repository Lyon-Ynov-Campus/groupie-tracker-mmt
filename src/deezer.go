package musica

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

type BlindTestTrack struct {
	Title      string
	Artist     string
	PreviewURL string
	CoverURL   string
}

type deezerChartResponse struct {
	Data []deezerTrack `json:"data"`
}

type deezerTrack struct {
	Title   string       `json:"title"`
	Preview string       `json:"preview"`
	Artist  deezerArtist `json:"artist"`
	Album   deezerAlbum  `json:"album"`
}

type deezerArtist struct {
	Name string `json:"name"`
}

type deezerAlbum struct {
	Cover       string `json:"cover"`
	CoverMedium string `json:"cover_medium"`
	CoverBig    string `json:"cover_big"`
}

var deezerHTTPClient = &http.Client{
	Timeout: 5 * time.Second,
}

// pulls the current Deezer chart and returns a random track.
func fetchRandomPopularTrack(ctx context.Context) (BlindTestTrack, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.deezer.com/chart/0/tracks?limit=100", nil)
	if err != nil {
		return BlindTestTrack{}, err
	}

	resp, err := deezerHTTPClient.Do(req)
	if err != nil {
		return BlindTestTrack{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return BlindTestTrack{}, fmt.Errorf("error1 deezer returned status %d", resp.StatusCode)
	}

	var chart deezerChartResponse
	if err := json.NewDecoder(resp.Body).Decode(&chart); err != nil {
		return BlindTestTrack{}, err
	}

	if len(chart.Data) == 0 {
		return BlindTestTrack{}, errors.New("error2 deezer returned no tracks")
	}

	rand.Seed(time.Now().UnixNano())
	start := rand.Intn(len(chart.Data)) // so not always the same song

	for i := 0; i < len(chart.Data); i++ {
		idx := (start + i) % len(chart.Data)
		tr := chart.Data[idx]
		if tr.Preview == "" {
			continue
		}

		cover := tr.Album.CoverMedium
		if cover == "" {
			cover = tr.Album.Cover
		}
		if cover == "" {
			cover = tr.Album.CoverBig
		}

		return BlindTestTrack{
			Title:      tr.Title,
			Artist:     tr.Artist.Name,
			PreviewURL: tr.Preview,
			CoverURL:   cover,
		}, nil
	}

	return BlindTestTrack{}, errors.New("error3 no preview available in Deezer chart response")
}

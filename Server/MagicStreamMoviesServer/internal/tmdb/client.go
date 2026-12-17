// Package tmdb reads movie data from The Movie Database.
package tmdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	imageBase    = "https://image.tmdb.org/t/p/w500"
	backdropBase = "https://image.tmdb.org/t/p/w1280"
)

var ErrNotConfigured = errors.New("TMDB_API_KEY is not set")

type Client struct {
	key     string
	baseURL string
	http    *http.Client
}

type Result struct {
	ID          int    `json:"tmdb_id"`
	Title       string `json:"title"`
	ReleaseDate string `json:"release_date"`
	PosterPath  string `json:"poster_path"`
}

type Details struct {
	BackdropPath string
	ImdbID       string
	Title        string
	PosterPath   string
	YouTubeID    string
	Genres       []string
}

func New(key string) *Client {
	return &Client{key: key, baseURL: "https://api.themoviedb.org/3", http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) Search(ctx context.Context, query string) ([]Result, error) {
	var body struct {
		Results []struct {
			ID          int    `json:"id"`
			Title       string `json:"title"`
			ReleaseDate string `json:"release_date"`
			PosterPath  string `json:"poster_path"`
		} `json:"results"`
	}
	if err := c.get(ctx, "/search/movie", url.Values{"query": {query}}, &body); err != nil {
		return nil, err
	}

	results := make([]Result, 0, len(body.Results))
	for _, r := range body.Results {
		results = append(results, Result{ID: r.ID, Title: r.Title, ReleaseDate: r.ReleaseDate, PosterPath: posterURL(r.PosterPath)})
	}
	return results, nil
}

func (c *Client) Details(ctx context.Context, id int) (Details, error) {
	var body struct {
		ImdbID       string `json:"imdb_id"`
		Title        string `json:"title"`
		PosterPath   string `json:"poster_path"`
		BackdropPath string `json:"backdrop_path"`
		Genres       []struct {
			Name string `json:"name"`
		} `json:"genres"`
		Videos struct {
			Results []video `json:"results"`
		} `json:"videos"`
	}
	path := "/movie/" + strconv.Itoa(id)
	if err := c.get(ctx, path, url.Values{"append_to_response": {"videos"}}, &body); err != nil {
		return Details{}, err
	}

	details := Details{
		ImdbID:     body.ImdbID,
		Title:      body.Title,
		PosterPath: posterURL(body.PosterPath),
		YouTubeID:  trailer(body.Videos.Results),
	}
	if body.BackdropPath != "" {
		details.BackdropPath = backdropBase + body.BackdropPath
	}
	for _, g := range body.Genres {
		details.Genres = append(details.Genres, g.Name)
	}
	return details, nil
}

func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	if c.key == "" {
		return ErrNotConfigured
	}
	// TMDB issues two kinds of key: a long token (header) and a short one (query).
	bearer := strings.HasPrefix(c.key, "eyJ")
	if !bearer {
		query.Set("api_key", c.key)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path+"?"+query.Encode(), nil)
	if err != nil {
		return err
	}
	if bearer {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}

	res, err := c.http.Do(req)
	if err != nil {
		// url.Error includes the full URL, which would put the key in the logs.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return fmt.Errorf("TMDB request %s: %w", path, err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("TMDB request %s: status %d", path, res.StatusCode)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

type video struct {
	Key      string `json:"key"`
	Site     string `json:"site"`
	Type     string `json:"type"`
	Official bool   `json:"official"`
}

func trailer(videos []video) string {
	fallback := ""
	for _, v := range videos {
		if v.Site != "YouTube" || v.Type != "Trailer" {
			continue
		}
		if v.Official {
			return v.Key
		}
		if fallback == "" {
			fallback = v.Key
		}
	}
	return fallback
}

func posterURL(path string) string {
	if path == "" {
		return ""
	}
	return imageBase + path
}

package tmdb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDetails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/movie/27205" || r.URL.Query().Get("api_key") != "secretkey" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Write([]byte(`{"imdb_id":"tt1375666","title":"Inception","poster_path":"/p.jpg",
			"genres":[{"name":"Action"}],
			"videos":{"results":[
				{"key":"teaser","site":"YouTube","type":"Teaser","official":true},
				{"key":"fan","site":"YouTube","type":"Trailer","official":false},
				{"key":"real","site":"YouTube","type":"Trailer","official":true}]}}`))
	}))
	defer server.Close()

	client := New("secretkey")
	client.baseURL = server.URL

	got, err := client.Details(context.Background(), 27205)
	if err != nil {
		t.Fatal(err)
	}
	if got.ImdbID != "tt1375666" || got.YouTubeID != "real" || got.PosterPath != imageBase+"/p.jpg" || len(got.Genres) != 1 {
		t.Errorf("details = %+v", got)
	}

	server.Close()
	_, err = client.Details(context.Background(), 27205)
	if err == nil || strings.Contains(err.Error(), "secretkey") {
		t.Errorf("error must exist and hide the key: %v", err)
	}
}

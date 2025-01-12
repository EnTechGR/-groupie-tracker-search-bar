package handlers

import (
	"encoding/json"
	"groupie-tracker/data"
	"groupie-tracker/models"
	"net/http"
	"strings"
)

type SearchSuggestion struct {
	Text string `json:"text"`
	Type string `json:"type"`
}

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	artists, err := data.FetchArtists()
	if err != nil {
		RenderErrorTemplate(w, http.StatusInternalServerError, "Unable to fetch artists")
		return
	}

	results := searchArtists(artists, query)

	data := struct {
		Artists []models.Artist
		Query   string
	}{
		Artists: results,
		Query:   query,
	}

	err = Templates.ExecuteTemplate(w, "search.html", data)
	if err != nil {
		RenderErrorTemplate(w, http.StatusInternalServerError, "Error rendering template")
		return
	}
}

func SuggestHandler(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if query == "" {
		json.NewEncoder(w).Encode([]SearchSuggestion{})
		return
	}

	artists, err := data.FetchArtists()
	if err != nil {
		http.Error(w, "Unable to fetch data", http.StatusInternalServerError)
		return
	}

	suggestions := generateSuggestions(artists, query)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(suggestions)
}

func searchArtists(artists []models.Artist, query string) []models.Artist {
	query = strings.ToLower(query)
	var results []models.Artist
	seen := make(map[int]bool)

	for _, artist := range artists {
		if seen[artist.ID] {
			continue
		}

		if matchesArtist(artist, query) {
			results = append(results, artist)
			seen[artist.ID] = true
		}
	}

	return results
}

func generateSuggestions(artists []models.Artist, query string) []SearchSuggestion {
	var suggestions []SearchSuggestion
	seen := make(map[string]bool)

	for _, artist := range artists {
		// Artist name
		if strings.Contains(strings.ToLower(artist.Name), query) {
			suggestion := artist.Name + "|artist"
			if !seen[suggestion] {
				suggestions = append(suggestions, SearchSuggestion{
					Text: artist.Name,
					Type: "artist",
				})
				seen[suggestion] = true
			}
		}

		// Members
		for _, member := range artist.Members {
			if strings.Contains(strings.ToLower(member), query) {
				suggestion := member + "|member"
				if !seen[suggestion] {
					suggestions = append(suggestions, SearchSuggestion{
						Text: member,
						Type: "member",
					})
					seen[suggestion] = true
				}
			}
		}

		// Locations
		for _, location := range artist.LocationsData.Locations {
			if strings.Contains(strings.ToLower(location), query) {
				suggestion := location + "|location"
				if !seen[suggestion] {
					suggestions = append(suggestions, SearchSuggestion{
						Text: location,
						Type: "location",
					})
					seen[suggestion] = true
				}
			}
		}

		// First Album
		if strings.Contains(strings.ToLower(artist.FirstAlbum), query) {
			suggestion := artist.FirstAlbum + "|album"
			if !seen[suggestion] {
				suggestions = append(suggestions, SearchSuggestion{
					Text: artist.FirstAlbum,
					Type: "first album",
				})
				seen[suggestion] = true
			}
		}

		// Creation Date
		creationDate := string(artist.CreationDate)
		if strings.Contains(creationDate, query) {
			suggestion := creationDate + "|date"
			if !seen[suggestion] {
				suggestions = append(suggestions, SearchSuggestion{
					Text: creationDate,
					Type: "creation date",
				})
				seen[suggestion] = true
			}
		}
	}

	return suggestions
}

func matchesArtist(artist models.Artist, query string) bool {
	if strings.Contains(strings.ToLower(artist.Name), query) {
		return true
	}

	for _, member := range artist.Members {
		if strings.Contains(strings.ToLower(member), query) {
			return true
		}
	}

	for _, location := range artist.LocationsData.Locations {
		if strings.Contains(strings.ToLower(location), query) {
			return true
		}
	}

	if strings.Contains(strings.ToLower(artist.FirstAlbum), query) {
		return true
	}

	if strings.Contains(string(artist.CreationDate), query) {
		return true
	}

	return false
}

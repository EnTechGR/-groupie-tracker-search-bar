package handlers

import (
	"encoding/json"
	"fmt"
	"groupie-tracker/data"
	"groupie-tracker/models"
	"net/http"
	"strings"
	"time"
)

type SearchSuggestion struct {
	Text string `json:"text"`
	Type string `json:"type"`
	URL  string `json:"url"`
}

// SearchResult represents grouped search results by category
type SearchResult struct {
	Artists       []ArtistMatch     `json:"artists"`
	Members       []MemberMatch     `json:"members"`
	Locations     []LocationMatch   `json:"locations"`
	CreationDates []CreationMatch   `json:"creationDates"`
	FirstAlbums   []FirstAlbumMatch `json:"firstAlbums"`
}

type ArtistMatch struct {
	Artist models.Artist `json:"artist"`
	Name   string        `json:"name"`
}

type MemberMatch struct {
	Artist models.Artist `json:"artist"`
	Member string        `json:"member"`
}

type LocationMatch struct {
	Artist   models.Artist `json:"artist"`
	Location string        `json:"location"`
}

type CreationMatch struct {
	Artist       models.Artist `json:"artist"`
	CreationDate int           `json:"creationDate"`
}

type FirstAlbumMatch struct {
	Artist     models.Artist `json:"artist"`
	FirstAlbum string        `json:"firstAlbum"`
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

	results := searchArtistsGrouped(artists, query)

	data := struct {
		Results SearchResult
		Query   string
	}{
		Results: results,
		Query:   query,
	}

	err = Templates.ExecuteTemplate(w, "search.html", data)
	if err != nil {
		RenderErrorTemplate(w, http.StatusInternalServerError, "Error rendering template")
		return
	}
}

func searchArtistsGrouped(artists []models.Artist, query string) SearchResult {
    query = strings.TrimSpace(strings.ToLower(query))
    results := SearchResult{}

    // Define specific date format types
    const (
        FULL_DATE = iota
        YEAR_ONLY
        MONTH_YEAR
        NOT_DATE
    )

    // Determine query type and parse date
    var parsedDate time.Time
    var dateType = NOT_DATE

    if len(query) == 4 { // Year format (1973)
        if t, err := time.Parse("2006", query); err == nil {
            parsedDate = t
            dateType = YEAR_ONLY
        }
    } else if len(query) == 7 { // Month-year format (01-1973)
        if t, err := time.Parse("01-2006", query); err == nil {
            parsedDate = t
            dateType = MONTH_YEAR
        }
    } else if len(query) == 10 { // Full date format (05-08-1973)
        if t, err := time.Parse("02-01-2006", query); err == nil {
            parsedDate = t
            dateType = FULL_DATE
        }
    }

    for _, artist := range artists {
        // Check artist name
        if strings.Contains(strings.ToLower(artist.Name), query) {
            results.Artists = append(results.Artists, ArtistMatch{
                Artist: artist,
                Name:   artist.Name,
            })
        }

        // Check members
        for _, member := range artist.Members {
            if strings.Contains(strings.ToLower(member), query) {
                results.Members = append(results.Members, MemberMatch{
                    Artist: artist,
                    Member: member,
                })
            }
        }

        // Check locations
        for _, location := range artist.LocationsData.Locations {
            if strings.Contains(strings.ToLower(location), query) {
                results.Locations = append(results.Locations, LocationMatch{
                    Artist:   artist,
                    Location: location,
                })
            }
        }

        // Check creation date - only when query is a year
        if dateType == YEAR_ONLY && artist.CreationDate == parsedDate.Year() {
            results.CreationDates = append(results.CreationDates, CreationMatch{
                Artist:       artist,
                CreationDate: artist.CreationDate,
            })
        }

        // Check first album - only when query format matches the album date format
        if dateType != NOT_DATE {
            switch dateType {
            case FULL_DATE:
                // Only check if the album date is in full date format
                if albumDate, err := time.Parse("02-01-2006", artist.FirstAlbum); err == nil {
                    if albumDate.Equal(parsedDate) {
                        results.FirstAlbums = append(results.FirstAlbums, FirstAlbumMatch{
                            Artist:     artist,
                            FirstAlbum: artist.FirstAlbum,
                        })
                    }
                }
            case MONTH_YEAR:
                // Only check if the album date includes month and year
                if albumDate, err := time.Parse("01-2006", artist.FirstAlbum); err == nil {
                    if albumDate.Equal(parsedDate) {
                        results.FirstAlbums = append(results.FirstAlbums, FirstAlbumMatch{
                            Artist:     artist,
                            FirstAlbum: artist.FirstAlbum,
                        })
                    }
                }
            }
            // Year-only queries don't match album dates
        } else if strings.Contains(strings.ToLower(artist.FirstAlbum), query) {
            // Non-date queries can still match album dates as text
            results.FirstAlbums = append(results.FirstAlbums, FirstAlbumMatch{
                Artist:     artist,
                FirstAlbum: artist.FirstAlbum,
            })
        }
    }

    return results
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

	results := searchArtistsGrouped(artists, query)
	suggestions := generateSuggestionsFromResults(results)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(suggestions)
}

func generateSuggestionsFromResults(results SearchResult) []SearchSuggestion {
	var suggestions []SearchSuggestion
	seen := make(map[string]bool)

	// Add artist suggestions
	for _, match := range results.Artists {
		key := match.Name + "|artist"
		if !seen[key] {
			suggestions = append(suggestions, SearchSuggestion{
				Text: match.Name + " - artist/band",
				Type: "artist/band",
				URL:  fmt.Sprintf("/artist/%d", match.Artist.ID),
			})
			seen[key] = true
		}
	}

	// Add member suggestions
	for _, match := range results.Members {
		key := match.Member + "|member|" + match.Artist.Name
		if !seen[key] {
			suggestions = append(suggestions, SearchSuggestion{
				Text: match.Artist.Name + " - member: " + match.Member,
				Type: "member",
				URL:  fmt.Sprintf("/artist/%d", match.Artist.ID),
			})
			seen[key] = true
		}
	}

	// Add location suggestions
	for _, match := range results.Locations {
		key := match.Location + "|location|" + match.Artist.Name
		if !seen[key] {
			suggestions = append(suggestions, SearchSuggestion{
				Text: match.Artist.Name + " - location: " + match.Location,
				Type: "location",
				URL:  fmt.Sprintf("/artist/%d", match.Artist.ID),
			})
			seen[key] = true
		}
	}

	// Add creation date suggestions
	for _, match := range results.CreationDates {
		key := fmt.Sprint(match.CreationDate) + "|date|" + match.Artist.Name
		if !seen[key] {
			suggestions = append(suggestions, SearchSuggestion{
				Text: match.Artist.Name + " - creation date: " + fmt.Sprint(match.CreationDate),
				Type: "creation date",
				URL:  fmt.Sprintf("/artist/%d", match.Artist.ID),
			})
			seen[key] = true
		}
	}

	// Add first album suggestions
	for _, match := range results.FirstAlbums {
		key := match.FirstAlbum + "|album|" + match.Artist.Name
		if !seen[key] {
			suggestions = append(suggestions, SearchSuggestion{
				Text: match.Artist.Name + " - first album: " + match.FirstAlbum,
				Type: "first album",
				URL:  fmt.Sprintf("/artist/%d", match.Artist.ID),
			})
			seen[key] = true
		}
	}

	return suggestions
}

func extractYearFromAlbumDate(albumDate string) int {
	formats := []string{"02-01-2006", "2006", "01-2006"}
	for _, format := range formats {
		if t, err := time.Parse(format, albumDate); err == nil {
			return t.Year()
		}
	}
	return 0 // Return 0 if the year can't be parsed
}

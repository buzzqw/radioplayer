package radiobrowser

import (
	"context"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/buzzqw/radioplayer/internal/models"
)

var countryAliases = map[string]string{
	"italia":         "Italy",
	"italy":          "Italy",
	"it":             "Italy",
	"francia":        "France",
	"france":         "France",
	"fr":             "France",
	"germania":       "Germany",
	"germany":        "Germany",
	"de":             "Germany",
	"spagna":         "Spain",
	"spain":          "Spain",
	"es":             "Spain",
	"uk":             "United Kingdom",
	"inghilterra":    "United Kingdom",
	"britain":        "United Kingdom",
	"gb":             "United Kingdom",
	"usa":            "United States",
	"america":        "United States",
	"us":             "United States",
	"svizzera":       "Switzerland",
	"switzerland":    "Switzerland",
	"ch":             "Switzerland",
	"austria":        "Austria",
	"at":             "Austria",
	"olanda":         "Netherlands",
	"netherlands":    "Netherlands",
	"nl":             "Netherlands",
	"belgio":         "Belgium",
	"belgium":        "Belgium",
	"be":             "Belgium",
	"portogallo":     "Portugal",
	"portugal":       "Portugal",
	"pt":             "Portugal",
	"brasile":        "Brazil",
	"brazil":         "Brazil",
	"br":             "Brazil",
	"giappone":       "Japan",
	"japan":          "Japan",
	"jp":             "Japan",
	"canada":         "Canada",
	"polonia":        "Poland",
	"poland":         "Poland",
	"grecia":         "Greece",
	"greece":         "Greece",
	"irlanda":        "Ireland",
	"ireland":        "Ireland",
	"svezia":         "Sweden",
	"sweden":         "Sweden",
	"norvegia":       "Norway",
	"norway":         "Norway",
	"russia":         "Russian Federation",
	"argentina":      "Argentina",
	"messico":        "Mexico",
	"mexico":         "Mexico",
}

var stopWords = map[string]bool{
	"anni": true, "anno": true, "musica": true, "music": true,
	"radio": true, "stazioni": true, "di": true, "da": true,
	"in": true, "con": true, "per": true, "e": true, "the": true,
}

var tokenSynonyms = map[string][]string{
	"60":         {"60s", "60", "sixties", "1960"},
	"60s":        {"60s", "60", "sixties", "1960"},
	"sessanta":   {"60s", "60", "sixties"},
	"70":         {"70s", "70", "seventies", "1970"},
	"70s":        {"70s", "70", "seventies", "1970"},
	"settanta":   {"70s", "70", "seventies"},
	"80":         {"80s", "80", "eighties", "1980"},
	"80s":        {"80s", "80", "eighties", "1980"},
	"ottanta":    {"80s", "80", "eighties"},
	"90":         {"90s", "90", "nineties", "1990"},
	"90s":        {"90s", "90", "nineties", "1990"},
	"novanta":    {"90s", "90", "nineties"},
	"2000":       {"00s", "2000", "2000s"},
	"00s":        {"00s", "2000", "2000s"},
	"classica":   {"classical", "classica", "classic"},
	"notizie":    {"news", "talk", "notizie"},
	"elettronica": {"electronic", "electro", "elettronica"},
	"italiana":   {"italian", "italy", "italia", "italiana"},
	"italiano":   {"italian", "italy", "italia", "italiano"},
	"chill":      {"chill", "chillout", "lounge", "ambient"},
	"lounge":     {"lounge", "chillout", "chill"},
}

// ParsedQuery represents a multi-token query broken into country, tags, and local filter groups.
type ParsedQuery struct {
	Raw          string
	Country      string
	Tags         []string
	FilterGroups [][]string // each group is a list of synonyms; at least one must match
}

// ParseSmartQuery extracts country aliases, era/style tags, and synonym groups from free-form input.
func ParseSmartQuery(raw string) ParsedQuery {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(raw)))
	pq := ParsedQuery{Raw: raw}

	for _, tok := range fields {
		if stopWords[tok] {
			continue
		}
		if country, ok := countryAliases[tok]; ok && pq.Country == "" {
			pq.Country = country
			pq.FilterGroups = append(pq.FilterGroups, []string{tok, strings.ToLower(country)})
			continue
		}
		if syns, ok := tokenSynonyms[tok]; ok {
			pq.FilterGroups = append(pq.FilterGroups, syns)
			pq.Tags = append(pq.Tags, syns[0])
			continue
		}
		pq.FilterGroups = append(pq.FilterGroups, []string{tok})
		pq.Tags = append(pq.Tags, tok)
	}
	return pq
}

// MatchStationText checks whether haystack (already lowercased) satisfies all token groups in pq.
// Returns (matchedAll, matchedCount).
func (pq ParsedQuery) MatchStationText(haystack string) (bool, int) {
	if len(pq.FilterGroups) == 0 {
		if strings.TrimSpace(pq.Raw) == "" {
			return true, 0
		}
		ok := strings.Contains(haystack, strings.ToLower(strings.TrimSpace(pq.Raw)))
		if ok {
			return true, 1
		}
		return false, 0
	}

	hits := 0
	for _, group := range pq.FilterGroups {
		groupMatched := false
		for _, alt := range group {
			if strings.Contains(haystack, alt) {
				groupMatched = true
				break
			}
		}
		if groupMatched {
			hits++
		}
	}
	return hits == len(pq.FilterGroups), hits
}

// StationSearchHaystack builds a lowercased searchable string for a RadioStation.
func StationSearchHaystack(st models.RadioStation) string {
	var b strings.Builder
	b.WriteString(st.Name)
	b.WriteByte(' ')
	b.WriteString(st.Group())
	b.WriteByte(' ')
	b.WriteString(st.URL)
	if st.Metadata != nil {
		for _, k := range []string{"rb-country", "rb-tags", "rb-codec", "tvg-name"} {
			if v := st.Metadata[k]; v != "" {
				b.WriteByte(' ')
				b.WriteString(v)
			}
		}
	}
	return strings.ToLower(b.String())
}

// SmartSearch searches RadioBrowser using country + tags/name inferred from free-form text,
// then ranks and filters results across all tokens.
func (a *API) SmartSearch(ctx context.Context, query string, limit int) []models.RadioStation {
	a.setError("")
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return nil
	}
	if limit <= 0 {
		limit = 25
	}

	pq := ParseSmartQuery(trimmed)
	key := cacheKey{
		query:  "smart:" + strings.ToLower(trimmed),
		limit:  limit,
		offset: 0,
	}

	a.mu.Lock()
	if cached, ok := a.cache[key]; ok {
		out := make([]models.RadioStation, len(cached))
		copy(out, cached)
		a.mu.Unlock()
		return out
	}
	a.mu.Unlock()

	params := url.Values{}
	if pq.Country != "" {
		params.Set("country", pq.Country)
	}
	if len(pq.Tags) > 1 {
		params.Set("tagList", strings.Join(pq.Tags, ","))
	} else if len(pq.Tags) == 1 {
		params.Set("tag", pq.Tags[0])
	} else if pq.Country == "" {
		params.Set("name", trimmed)
	}
	params.Set("limit", "60")
	params.Set("hidebroken", "true")
	params.Set("order", "votes")
	params.Set("reverse", "true")

	items, ok := a.getJSONCtx(ctx, "/stations/search", params)
	if !ok {
		return nil
	}

	// If tagList was too strict on RadioBrowser (e.g., station has "60s" in name instead of tags),
	// retry with country + primary tag or name fallback so local multi-token ranking can match it.
	if len(items) == 0 && len(pq.Tags) > 1 {
		fallbackParams := url.Values{}
		if pq.Country != "" {
			fallbackParams.Set("country", pq.Country)
		}
		fallbackParams.Set("tag", pq.Tags[len(pq.Tags)-1])
		fallbackParams.Set("limit", "60")
		fallbackParams.Set("hidebroken", "true")
		fallbackParams.Set("order", "votes")
		fallbackParams.Set("reverse", "true")
		if fb, fbOK := a.getJSONCtx(ctx, "/stations/search", fallbackParams); fbOK && len(fb) > 0 {
			items = fb
		}
	}

	if len(items) == 0 && pq.Country == "" && len(pq.Tags) > 0 {
		fallbackParams := url.Values{}
		fallbackParams.Set("name", pq.Tags[0])
		fallbackParams.Set("limit", "60")
		fallbackParams.Set("hidebroken", "true")
		fallbackParams.Set("order", "votes")
		fallbackParams.Set("reverse", "true")
		if fb, fbOK := a.getJSONCtx(ctx, "/stations/search", fallbackParams); fbOK && len(fb) > 0 {
			items = fb
		}
	}

	candidates := convertRBStations(items)

	type scored struct {
		st   models.RadioStation
		hits int
		all  bool
	}
	var allMatched []models.RadioStation
	var partial []scored

	for _, st := range candidates {
		allOK, hits := pq.MatchStationText(StationSearchHaystack(st))
		if allOK {
			allMatched = append(allMatched, st)
		} else if hits > 0 {
			partial = append(partial, scored{st: st, hits: hits})
		}
	}

	results := allMatched
	if len(results) == 0 && len(partial) > 0 {
		sort.SliceStable(partial, func(i, j int) bool {
			if partial[i].hits != partial[j].hits {
				return partial[i].hits > partial[j].hits
			}
			vi, _ := strconv.Atoi(partial[i].st.Metadata["rb-votes"])
			vj, _ := strconv.Atoi(partial[j].st.Metadata["rb-votes"])
			return vi > vj
		})
		for _, p := range partial {
			results = append(results, p.st)
		}
	}
	if len(results) > limit {
		results = results[:limit]
	}

	a.putCache(key, results)
	return results
}

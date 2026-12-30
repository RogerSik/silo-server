package metadata

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/Silo-Server/silo-server/internal/catalog"
	"github.com/Silo-Server/silo-server/internal/contentid"
)

// A series in an English library gets its seasons and episodes in a saved
// language too. The library's NFO files are English, so they set the base
// text and never the German one.
func TestRefreshStoresEpisodesInSavedLanguagesDB(t *testing.T) {
	type refresh func(t *testing.T, f *identifyLockFixture, series string) error
	whole := func(t *testing.T, f *identifyLockFixture, series string) error {
		_, err := f.service.Process(t.Context(), ProcessRequest{ContentID: series, Mode: ModeManualRefresh})
		return err
	}
	season := func(t *testing.T, f *identifyLockFixture, series string) error {
		return f.service.refreshSeriesChildTarget(t.Context(), series, 1, 0, 0, ModeManualRefresh, nil)
	}
	for i, tc := range []struct {
		name, saved, failIn string
		refresh             refresh
		want                string
	}{
		{name: "series", saved: "de", refresh: whole, want: "Der Anfang"},
		{name: "season", saved: "de", refresh: season, want: "Der Anfang"},
		{name: "nothing saved", refresh: whole},
		{name: "every language saved", saved: "all", refresh: whole},
		{name: "saved language fails", saved: "de", failIn: "de", refresh: whole},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pool := chainBuiltinTestPool(t)
			f := newIdentifyLockFixture(pool)
			series, tvdbID, _ := insertRenumberTestSeries(t, pool, 700_000_000+int64(i)*10_000_000, "Saved languages show")
			folder := insertTestFolder(t, pool, "series")
			if _, err := pool.Exec(t.Context(), `INSERT INTO media_item_libraries (content_id, media_folder_id) VALUES ($1, $2)`, series, folder); err != nil {
				t.Fatal(err)
			}
			if err := f.providerIDs.ReplaceByContentID(t.Context(), series, map[string]string{"tvdb": tvdbID}); err != nil {
				t.Fatal(err)
			}
			seedEpisodeRows(t, f, series, "a"+tvdbID)
			text := func(title string) *MetadataResult {
				return &MetadataResult{Title: title, ProviderIDs: map[string]string{"tvdb": tvdbID}}
			}
			episode := func(title string) []EpisodeResult {
				return []EpisodeResult{{SeasonNumber: 1, EpisodeNumber: 1, Title: title, Overview: title + ".", ProviderIDs: map[string]string{"tvdb": "a" + tvdbID}}}
			}
			tvdb := &languageTextProvider{slug: "tvdb", types: []string{"series"}, failIn: tc.failIn,
				items:    map[string]*MetadataResult{"en": text("Saved languages show"), "de": text("Serie")},
				seasons:  map[string][]SeasonResult{"en": {{SeasonNumber: 1, Title: "First"}}, "de": {{SeasonNumber: 1, Title: "Erste"}}},
				episodes: map[string][]EpisodeResult{"en": episode("The Start"), "de": episode("Der Anfang")},
			}
			nfo := &localEpisodeStubProvider{episodes: []EpisodeResult{{SeasonNumber: 1, EpisodeNumber: 1, Title: "NFO Start"}}}
			f.service.chainCache = map[string]chainCacheEntry{}
			for _, level := range []string{"series", "season", "episode"} {
				for _, id := range []int{0, folder} {
					f.service.chainCache[chainCacheKeyForTest(id, level)] = chainCacheEntry{providers: []Provider{nfo, tvdb}, expiresAt: time.Now().Add(time.Hour)}
				}
			}
			f.service.SetSavedLanguages(tc.saved)

			if err := tc.refresh(t, f, series); err != nil {
				t.Fatalf("refresh: %v", err)
			}

			stored, err := f.episodes.GetBySeriesAndNumber(t.Context(), series, 1, 1)
			if err != nil {
				t.Fatal(err)
			}
			if stored.Title != "NFO Start" || stored.DefaultMetadataLanguage != "en" {
				t.Errorf("base episode = %q in %q, want the English NFO's", stored.Title, stored.DefaultMetadataLanguage)
			}
			if got := germanEpisodeTitle(t, f, series); got != tc.want {
				t.Errorf("German episode title = %q, want %q", got, tc.want)
			}
			if asked := slices.Contains(tvdb.requested, "de"); asked != (tc.saved == "de") {
				t.Errorf("asked for German = %t with saved languages %q", asked, tc.saved)
			}
		})
	}
}

func germanEpisodeTitle(t *testing.T, f *identifyLockFixture, series string) string {
	t.Helper()
	id, _ := contentid.ForEpisode(series, 1, 1)
	loc, err := catalog.NewEpisodeLocalizationRepository(f.pool).Get(context.WithoutCancel(t.Context()), id, "de")
	if err != nil {
		t.Fatal(err)
	}
	if loc == nil {
		return ""
	}
	return loc.Title
}

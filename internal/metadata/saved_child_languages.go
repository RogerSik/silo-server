package metadata

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Providers send a movie's or series' text in every language at once, so one
// refresh can save it in all of metadata.saved_languages. Seasons and episodes
// come in the requested language only: a series needs a pass of its own for
// each saved language that no library holding it uses.

// savedChildLanguages are the saved languages a refresh of a series asks for
// after languages, those of its libraries. It is empty for anything but a
// series, for a request in one explicit language, and when every language is
// saved, since that would refresh each series dozens of times.
func (s *MetadataService) savedChildLanguages(ctx context.Context, req ProcessRequest, languages []string) ([]string, error) {
	saved := s.savedLanguages.Load()
	if saved.none() || saved.all || strings.TrimSpace(req.Language) != "" || req.writesFieldsOnly() {
		return nil, nil
	}
	series, err := s.requestsSeries(ctx, req)
	if err != nil || !series {
		return nil, err
	}
	covered := slices.Clone(languages)
	if req.ContentID != "" && s.libraryRepo != nil {
		// Another library's own refresh sets its language, from its NFO files too.
		own, err := s.libraryRepo.GetDistinctMetadataLanguagesForItem(ctx, req.ContentID)
		if err != nil {
			return nil, fmt.Errorf("loading item library languages: %w", err)
		}
		covered = append(covered, own...)
	}
	var out []string
	for tag := range saved.tags {
		if !slices.ContainsFunc(covered, func(l string) bool { return strings.EqualFold(strings.TrimSpace(l), tag) }) {
			out = append(out, tag)
		}
	}
	slices.Sort(out)
	return out, nil
}

func (s *MetadataService) requestsSeries(ctx context.Context, req ProcessRequest) (bool, error) {
	if req.Hints != nil && req.Hints.Type != "" {
		return req.Hints.Type == matchContentTypeSeries, nil
	}
	if req.ContentID == "" || s.itemRepo == nil {
		return false, nil
	}
	item, err := s.itemRepo.GetByID(ctx, req.ContentID)
	if err != nil {
		return false, fmt.Errorf("loading item type: %w", err)
	}
	return item != nil && strings.EqualFold(strings.TrimSpace(item.Type), matchContentTypeSeries), nil
}

// savedLanguageRequest is the pass of req in a saved language: a plain refresh
// of the item the libraries' passes matched, which neither matches nor resets
// it again.
func savedLanguageRequest(req ProcessRequest) ProcessRequest {
	req.Mode = ModeScheduledRefresh
	req.Hints = nil
	req.AdoptLanguage = false
	req.resetToProvider = false
	req.rebuildMatch = false
	req.identityCorrection = false
	req.sidecarMatch = nil
	req.skipLocal = true
	return req
}

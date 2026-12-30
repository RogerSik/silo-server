package access

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Silo-Server/silo-server/internal/settingscontract"
	"github.com/Silo-Server/silo-server/internal/settingskeys"
	"github.com/Silo-Server/silo-server/internal/userstore"
)

type serverSettingsMap map[string]string

func (m serverSettingsMap) Get(_ context.Context, key string) (string, error) { return m[key], nil }

// The administrator's metadata language applies to a profile that has not
// chosen one, and never over a profile's own choice.
func TestViewerPreferencesUseTheDefaultMetadataLanguage(t *testing.T) {
	chosen := func(language string) []userstore.SettingValue {
		value, _ := json.Marshal(language)
		return []userstore.SettingValue{{
			SettingIdentity: userstore.SettingIdentity{
				Key: settingskeys.CatalogMetadataLanguage, Scope: settingscontract.ScopeProfile, ProfileID: "p1",
			},
			Value: value,
		}}
	}
	for name, tc := range map[string]struct {
		stored string
		rows   []userstore.SettingValue
		want   string
	}{
		"no default":              {want: ""},
		"default applies":         {stored: `"de"`, want: "de"},
		"own choice wins":         {stored: `"de"`, rows: chosen("en"), want: "en"},
		"invalid default ignored": {stored: `not json`, want: ""},
	} {
		t.Run(name, func(t *testing.T) {
			defaults := serverSettingsMap{"defaults.catalog.metadata_language": tc.stored}
			got, err := ResolveViewerPreferencesStrict(t.Context(), ViewerPreferenceRows{Rows: tc.rows}, defaults, "p1")
			if err != nil {
				t.Fatal(err)
			}
			if got.PreferredMetadataLanguage != tc.want {
				t.Errorf("metadata language = %q, want %q", got.PreferredMetadataLanguage, tc.want)
			}
		})
	}
}

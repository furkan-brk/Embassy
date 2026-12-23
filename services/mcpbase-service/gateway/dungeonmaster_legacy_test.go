package gateway

import "testing"

func TestLegacyDungeonMasterPathIsRewritten(t *testing.T) {
	for in, want := range map[string]string{
		"/api/v1/guild-master/sessions":      "/api/v1/dungeon-master/sessions",
		"/api/v1//guild-master/sessions/5/":  "/api/v1/dungeon-master/sessions/5",
		"/api/v1/x/../guild-master/projects": "/api/v1/dungeon-master/projects",
		"/api/v1/dungeon-master/turns":       "/api/v1/dungeon-master/turns",
		"/api/v1/guild-masterful":            "/api/v1/guild-masterful",
		"/api/v1/guild-master/../policies":   "/api/v1/policies",
	} {
		if got := normalizeRoutePath(in); got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
}

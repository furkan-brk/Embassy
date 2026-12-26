package models_test

import (
	"testing"

	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
)

// character_data is jsonb in PostgreSQL, where "" is rejected with SQLSTATE
// 22P02. sqlite (this test DB) accepts it silently, so this test asserts on the
// value that is actually persisted rather than on an insert error.
func TestAgentCharacterDataDefaultsToValidJSON(t *testing.T) {
	db := testutil.NewTestDB(t)

	a := models.Agent{Title: "t", Prompt: "p"}
	if err := db.Create(&a).Error; err != nil {
		t.Fatalf("create: %v", err)
	}

	var got models.Agent
	if err := db.First(&got, a.ID).Error; err != nil {
		t.Fatalf("read back: %v", err)
	}
	if got.CharacterData != "{}" {
		t.Fatalf("character_data = %q, want %q", got.CharacterData, "{}")
	}
}

func TestAgentCharacterDataExplicitEmptyNormalized(t *testing.T) {
	db := testutil.NewTestDB(t)

	a := models.Agent{Title: "t", Prompt: "p", CharacterData: "   "}
	if err := db.Create(&a).Error; err != nil {
		t.Fatalf("create: %v", err)
	}

	var got models.Agent
	if err := db.First(&got, a.ID).Error; err != nil {
		t.Fatalf("read back: %v", err)
	}
	if got.CharacterData != "{}" {
		t.Fatalf("character_data = %q, want %q", got.CharacterData, "{}")
	}
}

func TestAgentCharacterDataPreservesRealPayload(t *testing.T) {
	db := testutil.NewTestDB(t)

	a := models.Agent{Title: "t", Prompt: "p", CharacterData: `{"x":1}`}
	if err := db.Create(&a).Error; err != nil {
		t.Fatalf("create: %v", err)
	}

	var got models.Agent
	if err := db.First(&got, a.ID).Error; err != nil {
		t.Fatalf("read back: %v", err)
	}
	if got.CharacterData != `{"x":1}` {
		t.Fatalf("character_data = %q, want payload preserved", got.CharacterData)
	}
}

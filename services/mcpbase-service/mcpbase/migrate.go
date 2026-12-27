// Creates the tables this service owns.

package mcpbase

import (
	"log"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
)

// Migrate runs AutoMigrate for the tables owned by the mcp-base service and
// drops the retired connector/bridge tables (data was demo-stage; the WS
// tunnel + consensus stack was removed with this service).
func Migrate() {
	if database.DB == nil {
		log.Fatal("Migrate called before database connection established")
	}
	if err := database.DB.AutoMigrate(
		&models.McpBase{},
		&models.CaseRun{},
		&models.BaseAssignment{},
		&models.BaseReport{},
	); err != nil {
		log.Fatalf("MCP Base Service migration failed: %v", err)
	}

	m := database.DB.Migrator()
	for _, tbl := range []string{"bridges", "case_agreements", "connectors"} {
		if m.HasTable(tbl) {
			if err := m.DropTable(tbl); err != nil {
				log.Printf("[mcpbase] drop legacy table %s failed: %v", tbl, err)
			} else {
				log.Printf("[mcpbase] dropped legacy table %s", tbl)
			}
		}
	}
	// case_runs used to hang off a bridge; the column is gone from the model.
	if m.HasColumn(&models.CaseRun{}, "bridge_id") {
		if err := m.DropColumn(&models.CaseRun{}, "bridge_id"); err != nil {
			log.Printf("[mcpbase] drop legacy column case_runs.bridge_id failed: %v", err)
		}
	}

	log.Println("MCP Base Service migrations complete")
}

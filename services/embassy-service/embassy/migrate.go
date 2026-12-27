// Creates the tables this service owns.

package embassy

import (
	"log"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
)

// Migrate runs AutoMigrate for all tables owned by the MCP Bridge Service.
func Migrate() {
	if database.DB == nil {
		log.Fatal("Migrate called before database connection established")
	}
	if err := database.DB.AutoMigrate(
		&models.ToolSet{},
		&models.ToolDef{},
		&models.ToolCallLog{},
		&models.AgentToolSetGrant{},
		&models.StdioPackage{},
		&models.ForeignCredential{},
	); err != nil {
		log.Fatalf("MCP Bridge Service migration failed: %v", err)
	}
	log.Println("MCP Bridge Service migrations complete")
}

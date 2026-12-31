package config

import (
	"log"

	"github.com/semutdev/goigniter/system/core"
	"github.com/semutdev/goigniter/system/libraries/database"
	_ "github.com/semutdev/goigniter/system/libraries/database/drivers"
)

// DB is the global database instance.
var DB *database.DB

// ConnectDB initializes the database connection (supports sqlite, mysql, and postgres).
func ConnectDB(cfgs ...*core.Config) {
	var cfg *core.Config
	if len(cfgs) > 0 && cfgs[0] != nil {
		cfg = cfgs[0]
	} else {
		var err error
		cfg, err = core.LoadConfig()
		if err != nil {
			panic("Failed to load config: " + err.Error())
		}
	}

	driver := cfg.DBDriver()
	dsn := cfg.DBDSN()

	var err error
	DB, err = database.Open(driver, dsn)
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}

	// Set as global default
	database.SetDefault(DB)

	log.Printf("Database connected (%s)!", driver)
}

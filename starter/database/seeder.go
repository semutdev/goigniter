package database

import (
	"log"

	"github.com/semutdev/goigniter/system/libraries/database"
)

// Seed creates initial starter tables if they do not exist yet.
func Seed(db *database.DB) {
	log.Println("Running database seeder...")
	createTables(db)
	log.Println("Database seeding completed!")
}

func createTables(db *database.DB) {
	var ddl string
	switch db.Driver().Name() {
	case "mysql":
		ddl = `CREATE TABLE IF NOT EXISTS users (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			email VARCHAR(255) NOT NULL UNIQUE,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`
	case "postgres", "postgresql":
		ddl = `CREATE TABLE IF NOT EXISTS users (
			id BIGSERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			email VARCHAR(255) NOT NULL UNIQUE,
			created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
		)`
	default:
		ddl = `CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT NOT NULL UNIQUE,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`
	}

	if _, err := db.Exec(ddl); err != nil {
		log.Printf("Error creating table: %v\n", err)
		return
	}
	log.Println("Tables created successfully!")
}

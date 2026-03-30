package tests

import (
	"log"
	"os"

	"github.com/timid-zy/dispatch-management-service/domain"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func SetupTestDB() (*gorm.DB, func()) {
	dbFile := "test.db"
	db, err := gorm.Open(sqlite.Open(dbFile), &gorm.Config{
		Logger: nil,
	})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	err = db.AutoMigrate(&domain.Admin{})
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	cleanup := func() {
		sqlDB, _ := db.DB()
		sqlDB.Close()
		os.Remove(dbFile)
	}

	return db, cleanup
}

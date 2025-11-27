package testutil

import (
	"testing"
)

func TestSetupTestDB(t *testing.T) {
	db, err := SetupTestDB()
	if err != nil {
		t.Fatalf("SetupTestDB failed: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get sql.DB: %v", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("failed to ping database: %v", err)
	}
}

func TestSetupTestRedis(t *testing.T) {
	client, err := SetupTestRedis()
	if err != nil {
		t.Fatalf("SetupTestRedis failed: %v", err)
	}
	defer client.Close()
}

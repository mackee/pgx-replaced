package replaced_test

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/mackee/pgx-replaced"
)

// Set PGX_REPLACED_TEST_DSN to run, such as
// postgres://postgres:mysecretpassword@localhost:5432/postgres
func TestRun(t *testing.T) {
	dsn := os.Getenv("PGX_REPLACED_TEST_DSN")
	if dsn == "" {
		t.Skip("PGX_REPLACED_TEST_DSN is not set")
	}
	db, err := sql.Open("pgx-replaced", dsn)
	if err != nil {
		t.Fatalf("error sql.Open: %s", err)
	}
	defer db.Close()
	// A temporary table is visible only in its connection.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("CREATE TEMPORARY TABLE `sample1` (`id` bigint PRIMARY KEY, `name` text)"); err != nil {
		t.Fatalf("error create table: %s", err)
	}
	if _, err := db.Exec("INSERT INTO `sample1` (`id`, `name`) VALUES (?, ?)", 1, "hogehoge"); err != nil {
		t.Fatalf("error insert: %s", err)
	}
	var (
		id   int64
		name string
	)
	if err := db.QueryRow("SELECT * FROM `sample1` WHERE id = ? AND name = ?", 1, "hogehoge").Scan(&id, &name); err != nil {
		t.Fatalf("error row.Scan: %s", err)
	}
	if id != 1 {
		t.Errorf("id is not 1")
	}
	if name != "hogehoge" {
		t.Errorf("name is not hogehoge")
	}
}

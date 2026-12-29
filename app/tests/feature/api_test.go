package feature_test

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"

	"app/tests"
)

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
}

func TestReadyWaitsForMigrations(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/ready").AssertOK()
	if _, err := db.Exec(client.Context(), `delete from migrations where id = (select max(id) from migrations)`); err != nil {
		t.Fatal(err)
	}
	client.GetJSON("/ready").AssertStatus(503)
}

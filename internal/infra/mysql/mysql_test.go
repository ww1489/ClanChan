package mysql

import (
	"strings"
	"testing"

	appconfig "github.com/example/go-web-template/internal/config"
)

func TestMigrationURLUsesMySQLScheme(t *testing.T) {
	cfg := appconfig.MySQLConfig{
		User:      "user",
		Password:  "pass",
		Host:      "127.0.0.1",
		Port:      "3306",
		DB:        "webapp",
		Charset:   "utf8mb4",
		ParseTime: true,
		Loc:       "Local",
	}

	url := MigrationURL(cfg)
	if !strings.HasPrefix(url, "mysql://") {
		t.Fatalf("expected mysql scheme, got %s", url)
	}
	if !strings.Contains(url, "webapp") {
		t.Fatalf("expected database name in url, got %s", url)
	}
}

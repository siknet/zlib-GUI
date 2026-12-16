package main

import (
	"path/filepath"
	"testing"
)

func TestNewAppAndDefaultDownloadsDir(t *testing.T) {
	app := NewApp()
	if app == nil {
		t.Fatal("NewApp() returned nil")
	}

	dir := defaultDownloadsDir()
	if dir == "" {
		t.Fatal("defaultDownloadsDir() returned empty string")
	}
	if filepath.Base(dir) != "books" {
		t.Fatalf("expected defaultDownloadsDir base to be 'books', got %q", filepath.Base(dir))
	}
}

func TestAppSetDomainAndGetConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())

	app := NewApp()
	got := app.SetDomain("https://z-lib.gd")
	if got != "https://z-lib.gd" {
		t.Fatalf("expected domain 'https://z-lib.gd', got %q", got)
	}
	if cfg := app.GetConfig(); cfg.Domain != "https://z-lib.gd" {
		t.Fatalf("expected GetConfig().Domain 'https://z-lib.gd', got %q", cfg.Domain)
	}
}

func TestAppSetDownloadPathAndLogout(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)

	app := NewApp()
	app.state.Cookies = map[string]string{"remix_userid": "123"}
	app.state.AccountEmail = "user@example.com"

	customDir := filepath.Join(tmp, "my-books")
	if got := app.SetDownloadPath(customDir); got != customDir {
		t.Fatalf("expected download path %q, got %q", customDir, got)
	}

	app.Logout()
	cfg := app.GetConfig()
	if len(cfg.Cookies) != 0 || cfg.AccountEmail != "" {
		t.Fatalf("expected Logout to clear credentials, got %+v", cfg)
	}
}

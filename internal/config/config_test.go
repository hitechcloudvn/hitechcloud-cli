package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSaveLoadRoundTripAndPermissions(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HITECHCLOUD_CONFIG_DIR", filepath.Join(dir, "cfg"))
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	c.Set("work", &Profile{APIURL: "https://example.test", AuthType: AuthPAT, Token: "hbuat_x"})
	if err := c.Save(); err != nil {
		t.Fatal(err)
	}
	p, _ := Path()
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && st.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, want 0600", st.Mode().Perm())
	}
	c2, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c2.CurrentProfile != "work" || c2.Get("work").Token != "hbuat_x" {
		t.Fatalf("round trip failed: %+v", c2)
	}
}

func TestProfileNameResolution(t *testing.T) {
	t.Setenv("HITECHCLOUD_PROFILE", "")
	c := &Config{Profiles: map[string]*Profile{}}
	if got := c.ProfileName(""); got != DefaultProfile {
		t.Fatalf("got %q", got)
	}
	c.CurrentProfile = "a"
	if got := c.ProfileName(""); got != "a" {
		t.Fatalf("got %q", got)
	}
	t.Setenv("HITECHCLOUD_PROFILE", "env")
	if got := c.ProfileName(""); got != "env" {
		t.Fatalf("got %q", got)
	}
	if got := c.ProfileName("flag"); got != "flag" {
		t.Fatalf("got %q", got)
	}
}

func TestDeleteMovesCurrent(t *testing.T) {
	c := &Config{Profiles: map[string]*Profile{}}
	c.Set("b", &Profile{})
	c.Set("a", &Profile{})
	if !c.Delete("a") || c.CurrentProfile != "b" {
		t.Fatalf("current = %q", c.CurrentProfile)
	}
	if c.Delete("missing") {
		t.Fatal("deleted missing profile")
	}
}

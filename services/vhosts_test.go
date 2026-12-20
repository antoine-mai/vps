package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)


func TestParseCaddyVHosts(t *testing.T) {
	config := map[string]any{"apps": map[string]any{"http": map[string]any{"servers": map[string]any{
		"srv0": map[string]any{
			"listen": []any{":443"},
			"routes": []any{map[string]any{
				"match":  []any{map[string]any{"host": []any{"example.com", "www.example.com"}}},
				"handle": []any{map[string]any{"handler": "reverse_proxy", "upstreams": []any{map[string]any{"dial": "127.0.0.1:8080"}}}},
			}},
		},
	}}}}
	output, _ := json.Marshal(config)
	hosts := parseCaddyVHosts(output, "/etc/caddy/Caddyfile")
	if len(hosts) != 1 {
		t.Fatalf("got %d hosts, want 1", len(hosts))
	}
	if hosts[0].Hostname != "example.com" || !hosts[0].TLS {
		t.Fatalf("unexpected host: %#v", hosts[0])
	}
	if !reflect.DeepEqual(hosts[0].Upstreams, []string{"127.0.0.1:8080"}) {
		t.Fatalf("unexpected upstreams: %#v", hosts[0].Upstreams)
	}
}

func TestRemoveCaddySiteBlock(t *testing.T) {
	input := "example.com, www.example.com {\n\treverse_proxy localhost:3000\n}\n\nother.test {\n\troot * /srv/example.com\n}\n"
	got, found := removeCaddySiteBlock(input, "www.example.com")
	if !found {
		t.Fatal("expected site block to be found")
	}
	if strings.Contains(got, "reverse_proxy") || !strings.Contains(got, "other.test") {
		t.Fatalf("unexpected Caddyfile after deletion: %q", got)
	}
}

func TestRemoveCaddySiteBlockDoesNotMatchDirective(t *testing.T) {
	input := "other.test {\n\treverse_proxy example.com:3000\n}\n"
	got, found := removeCaddySiteBlock(input, "example.com")
	if found || got != input {
		t.Fatal("directive value must not be treated as a site address")
	}
}

func TestParseApacheVHosts(t *testing.T) {
	output := `*:80 is a NameVirtualHost
         port 80 namevhost example.com (/etc/apache2/sites-enabled/example.conf:1)
         port 443 namevhost secure.example.com (/etc/apache2/sites-enabled/secure.conf:2)`
	hosts := parseApacheVHosts(output)
	if len(hosts) != 2 {
		t.Fatalf("got %d hosts, want 2", len(hosts))
	}
	if hosts[0].TLS || !hosts[1].TLS {
		t.Fatalf("unexpected TLS values: %#v", hosts)
	}
}

func TestServerForPort(t *testing.T) {
	output := `LISTEN 0 4096 *:80 *:* users:(("caddy",pid=8,fd=6))
LISTEN 0 4096 *:443 *:* users:(("caddy",pid=8,fd=7))`
	if server, listening := serverForPort(output, 80); server != "caddy" || !listening {
		t.Fatalf("port 80 = %q, %v", server, listening)
	}
	if server, listening := serverForPort(output, 443); server != "caddy" || !listening {
		t.Fatalf("port 443 = %q, %v", server, listening)
	}
}

func TestCaddyConstants(t *testing.T) {
	if !strings.Contains(CaddyImportDir, "mthan-users") {
		t.Fatalf("unexpected CaddyImportDir: %s", CaddyImportDir)
	}
	if CaddyUsersDir != "/etc/caddy/mthan-users" {
		t.Fatalf("unexpected CaddyUsersDir: %s", CaddyUsersDir)
	}
	expected := "/etc/caddy/mthan-users/testuser.caddy"
	if UserCaddyfilePath("testuser") != expected {
		t.Fatalf("UserCaddyfilePath(testuser) = %q, want %q", UserCaddyfilePath("testuser"), expected)
	}
}

func TestExtractCaddyHostnames(t *testing.T) {
	input := `# Comment
alice.example.com, www.alice.example.com {
	reverse_proxy localhost:8080
}

http://sub.domain.com:8443 {
	file_server
}
`
	hosts := extractCaddyHostnames(input)
	expected := []string{"alice.example.com", "www.alice.example.com", "sub.domain.com"}
	if !reflect.DeepEqual(hosts, expected) {
		t.Fatalf("extractCaddyHostnames() = %v, want %v", hosts, expected)
	}
}

func TestGenerateCaddySiteBlock(t *testing.T) {
	// 1. Port integer with TLS enabled
	proxyBlock, err := GenerateCaddySiteBlock(CreateVHostInput{
		Hostname: "my-app.com",
		Aliases:  []string{"www.my-app.com"},
		Port:     3000,
		Owner:    "alice",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(proxyBlock, "my-app.com, www.my-app.com {") || !strings.Contains(proxyBlock, "reverse_proxy localhost:3000") {
		t.Fatalf("unexpected proxy block: %s", proxyBlock)
	}

	// 2. Target string with HTTP only (TLS disabled)
	tlsFalse := false
	httpBlock, err := GenerateCaddySiteBlock(CreateVHostInput{
		Hostname: "api.test",
		Target:   "8080",
		TLS:      &tlsFalse,
		Owner:    "bob",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(httpBlock, "http://api.test {") || !strings.Contains(httpBlock, "reverse_proxy localhost:8080") {
		t.Fatalf("unexpected http block: %s", httpBlock)
	}

	// 3. Target host:port
	customTargetBlock, err := GenerateCaddySiteBlock(CreateVHostInput{
		Hostname: "custom.test",
		Target:   "127.0.0.1:9000",
		Owner:    "charlie",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(customTargetBlock, "custom.test {") || !strings.Contains(customTargetBlock, "reverse_proxy 127.0.0.1:9000") {
		t.Fatalf("unexpected custom target block: %s", customTargetBlock)
	}
}

func TestBuildSuspendedCaddyfile(t *testing.T) {
	original := `
# User hosts
example.com, www.example.com {
	reverse_proxy localhost:3000
}

http://dev.example.com {
	reverse_proxy localhost:4000
}
`
	suspended := buildSuspendedCaddyfile(original)
	if !strings.Contains(suspended, "example.com, www.example.com, http://dev.example.com {") {
		t.Fatalf("expected all site addresses preserved, got:\n%s", suspended)
	}
	if !strings.Contains(suspended, "Account Suspended") || !strings.Contains(suspended, "\" 503\n") {
		t.Fatalf("expected 503 Account Suspended page, got:\n%s", suspended)
	}
	if strings.HasPrefix(SuspendedUserCaddyfilePath("alice"), CaddyUsersDir+"/") {
		t.Fatalf("suspended backup must be outside %s, got %s", CaddyUsersDir, SuspendedUserCaddyfilePath("alice"))
	}
	if empty := buildSuspendedCaddyfile("# only comments\n"); empty != "" {
		t.Fatalf("expected empty output when no hosts exist, got:\n%s", empty)
	}
}

func TestListCaddyUsersInDir(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"bob.caddy", "root.caddy", "alice.caddy", ".hidden.caddy", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(""), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "subdir.caddy"), 0755); err != nil {
		t.Fatal(err)
	}

	got := listCaddyUsersInDir(dir)
	want := []string{"root", "alice", "bob"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("listCaddyUsersInDir() = %v, want %v", got, want)
	}
}

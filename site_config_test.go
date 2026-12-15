package docs_test

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func readFileText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func mustMatchGroup(t *testing.T, text, pattern, label string) string {
	t.Helper()
	re := regexp.MustCompile(pattern)
	m := re.FindStringSubmatch(text)
	if len(m) < 2 {
		t.Fatalf("failed to extract %s with pattern %q", label, pattern)
	}
	return m[1]
}

func TestHugoConfigMatchesOinkV1Contract(t *testing.T) {
	cfg := readFileText(t, "hugo.yaml")

	requiredEntries := []string{
		"wrapStandAloneImageWithinParagraph: false",
		"offline_search: true",
		"offline_search_index: summary",
		"offline_search_summary_length: 70",
		"offline_search_max_results: 10",
		"dark_mode: true",
		"sidebar_expand_levels: 2",
		"reading_time: false",
	}
	for _, want := range requiredEntries {
		if !strings.Contains(cfg, want) {
			t.Errorf("hugo.yaml missing required OINK v1 setting %q", want)
		}
	}

	deprecatedKeys := []string{
		"offlineSearch:",
		"offlineSearchIndex:",
		"offlineSearchSummaryLength:",
		"offlineSearchMaxResults:",
		"prism_syntax_highlighting:",
		"showLightDarkModeMenu:",
		"sidebar_search_disable:",
		"ul_show:",
		"readingtime:",
		"extended: true",
		"\n  links:\n",
	}
	for _, bad := range deprecatedKeys {
		if strings.Contains(cfg, bad) {
			t.Errorf("hugo.yaml still contains deprecated or unsupported key %q", strings.TrimSpace(bad))
		}
	}
}

func TestDependencyVersionsAligned(t *testing.T) {
	goMod := readFileText(t, "go.mod")
	vendorModules := readFileText(t, filepath.Join("_vendor", "modules.txt"))
	hugoYAML := readFileText(t, "hugo.yaml")
	wranglerTOML := readFileText(t, "wrangler.toml")
	readmeEN := readFileText(t, "README.md")
	readmeZH := readFileText(t, "README.zh.md")

	goVersion := mustMatchGroup(t, goMod, `(?m)^go\s+([0-9]+\.[0-9]+\.[0-9]+)$`, "go version in go.mod")
	oinkVersion := mustMatchGroup(t, goMod, `github\.com/pgsty/oink\s+(v[0-9]+\.[0-9]+\.[0-9]+)`, "oink version in go.mod")
	hugoVersion := mustMatchGroup(t, wranglerTOML, `HUGO_VERSION\s*=\s*"([0-9]+\.[0-9]+\.[0-9]+)"`, "HUGO_VERSION in wrangler.toml")
	hugoMinVersion := mustMatchGroup(t, hugoYAML, `(?m)^\s+min:\s*([0-9]+\.[0-9]+\.[0-9]+)$`, "module.hugoVersion.min in hugo.yaml")

	if !strings.Contains(vendorModules, "# github.com/pgsty/oink "+oinkVersion) {
		t.Errorf("_vendor/modules.txt does not match go.mod OINK version %s", oinkVersion)
	}

	for name, content := range map[string]string{
		"README.md":    readmeEN,
		"README.zh.md": readmeZH,
	} {
		for _, token := range []string{goVersion, oinkVersion, hugoVersion, hugoMinVersion} {
			if !strings.Contains(content, token) {
				t.Errorf("%s does not reference aligned version %q", name, token)
			}
		}
	}
}

func TestBilingualContentParity(t *testing.T) {
	enFiles := map[string]struct{}{}
	zhFiles := map[string]struct{}{}

	err := filepath.WalkDir("content", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		rel, err := filepath.Rel("content", path)
		if err != nil {
			return err
		}
		if base, ok := strings.CutSuffix(rel, ".zh.md"); ok {
			zhFiles[base] = struct{}{}
		} else if base, ok := strings.CutSuffix(rel, ".md"); ok {
			enFiles[base] = struct{}{}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk content: %v", err)
	}

	if len(enFiles) == 0 {
		t.Fatal("expected at least one English markdown document under content/")
	}
	for base := range enFiles {
		if _, ok := zhFiles[base]; !ok {
			t.Errorf("missing Chinese translation for content/%s.md", base)
		}
	}
	for base := range zhFiles {
		if _, ok := enFiles[base]; !ok {
			t.Errorf("missing English counterpart for content/%s.zh.md", base)
		}
	}
}

func contentRoute(rel string, isZH bool) string {
	slash := filepath.ToSlash(rel)
	var base string
	if isZH {
		base = strings.TrimSuffix(slash, ".zh.md")
	} else {
		base = strings.TrimSuffix(slash, ".md")
	}
	if base == "_index" {
		return "/"
	}
	if strings.HasSuffix(base, "/_index") {
		return "/" + strings.TrimSuffix(base, "/_index") + "/"
	}
	return "/" + base + "/"
}

func TestInternalLinksAndCardTargets(t *testing.T) {
	enRoutes := map[string]struct{}{}
	zhRoutes := map[string]struct{}{}
	var files []string

	err := filepath.WalkDir("content", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		files = append(files, p)
		rel, err := filepath.Rel("content", p)
		if err != nil {
			return err
		}
		if strings.HasSuffix(rel, ".zh.md") {
			zhRoutes[contentRoute(rel, true)] = struct{}{}
		} else {
			enRoutes[contentRoute(rel, false)] = struct{}{}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk content: %v", err)
	}

	cardLinkRe := regexp.MustCompile(`\{\{<\s*card\b[^>]*\blink="([^"]+)"`)
	cardIconRe := regexp.MustCompile(`\{\{<\s*card\b[^>]*\bicon="([^"]+)"`)
	oinkIconClassRe := regexp.MustCompile(`^fa-(solid|regular|brands) fa-[a-z0-9-]+$`)
	mdLinkRe := regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)\)`)

	for _, filePath := range files {
		text := readFileText(t, filePath)
		rel, _ := filepath.Rel("content", filePath)
		isZH := strings.HasSuffix(filePath, ".zh.md")
		curRoute := contentRoute(rel, isZH)

		for _, m := range cardLinkRe.FindAllStringSubmatch(text, -1) {
			target := strings.SplitN(m[1], "#", 2)[0]
			if isZH {
				if !strings.HasPrefix(target, "/zh/") {
					t.Errorf("%s: zh card link %q must be /zh/ rooted", filePath, m[1])
					continue
				}
				if _, ok := zhRoutes[strings.TrimPrefix(target, "/zh")]; !ok {
					t.Errorf("%s: broken zh card link %q", filePath, m[1])
				}
			} else {
				if !strings.HasPrefix(target, "/") || strings.HasPrefix(target, "/zh/") {
					t.Errorf("%s: en card link %q must be rooted without /zh/", filePath, m[1])
					continue
				}
				if _, ok := enRoutes[target]; !ok {
					t.Errorf("%s: broken en card link %q", filePath, m[1])
				}
			}
		}

		for _, m := range cardIconRe.FindAllStringSubmatch(text, -1) {
			if !oinkIconClassRe.MatchString(m[1]) {
				t.Errorf("%s: card icon %q does not match OINK v1.9.0 Font Awesome pair format", filePath, m[1])
			}
		}

		for _, m := range mdLinkRe.FindAllStringSubmatch(text, -1) {
			raw := m[1]
			if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") || strings.HasPrefix(raw, "mailto:") {
				continue
			}
			target := strings.SplitN(raw, "#", 2)[0]
			if target == "" {
				continue
			}
			var resolved string
			if strings.HasPrefix(target, "/") {
				resolved = target
			} else {
				baseDir := curRoute
				if isZH {
					baseDir = "/zh" + curRoute
				}
				resolved = path.Clean(path.Join(baseDir, target))
				if !strings.HasSuffix(resolved, "/") {
					resolved += "/"
				}
			}
			if isZH {
				if !strings.HasPrefix(resolved, "/zh/") {
					t.Errorf("%s: zh internal link %q resolved outside /zh/ (%q)", filePath, raw, resolved)
					continue
				}
				if _, ok := zhRoutes[strings.TrimPrefix(resolved, "/zh")]; !ok {
					t.Errorf("%s: broken zh internal link %q (resolved %q)", filePath, raw, resolved)
				}
			} else {
				if _, ok := enRoutes[resolved]; !ok {
					t.Errorf("%s: broken en internal link %q (resolved %q)", filePath, raw, resolved)
				}
			}
		}
	}
}

func TestDocsFollowAgentsConstraints(t *testing.T) {
	hugoYAML := readFileText(t, "hugo.yaml")
	logoPath := mustMatchGroup(t, hugoYAML, `(?m)^\s+logo:\s*(\S+)\s*$`, "params.logo in hugo.yaml")
	if _, err := os.Stat(filepath.Join("assets", filepath.FromSlash(logoPath))); err != nil {
		t.Errorf("params.logo %q missing under assets/: %v", logoPath, err)
	}

	err := filepath.WalkDir("content", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		text := readFileText(t, p)
		lower := strings.ToLower(text)
		for _, forbidden := range []string{
			"password_hash",
			"two_fa_secret",
			"?setup_token=",
			"code-inspector",
			"codex-acp",
		} {
			if strings.Contains(lower, forbidden) {
				t.Errorf("%s contains forbidden token %q", p, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk content: %v", err)
	}
}

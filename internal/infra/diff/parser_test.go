package diff

import (
	"strings"
	"testing"
)

func TestParseModifiedLines(t *testing.T) {
	parser := NewParser()
	tests := []struct {
		name     string
		rawDiff  string
		expected map[string]map[int]bool
	}{
		{
			name: "Standard addition",
			rawDiff: `diff --git a/main.go b/main.go
index a1b2c3d..e5f6g7h 100644
--- a/main.go
+++ b/main.go
@@ -10,4 +10,6 @@ func main() {
 	fmt.Println("Line 10")
 	fmt.Println("Line 11")
+	fmt.Println("Line 12 added")
+	fmt.Println("Line 13 added")
 	fmt.Println("Line 14")`,
			expected: map[string]map[int]bool{
				"main.go": {12: true, 13: true},
			},
		},
		{
			name: "With deletion",
			rawDiff: `diff --git a/main.go b/main.go
index a1b2c3d..e5f6g7h 100644
--- a/main.go
+++ b/main.go
@@ -10,4 +10,4 @@ func main() {
 	fmt.Println("Line 10")
-	fmt.Println("Line 11 deleted")
+	fmt.Println("Line 11 replaced")
 	fmt.Println("Line 12")`,
			expected: map[string]map[int]bool{
				"main.go": {11: true},
			},
		},
		{
			name: "Single line hunk",
			rawDiff: `diff --git a/helper.go b/helper.go
index a1b2c3d..e5f6g7h 100644
--- a/helper.go
+++ b/helper.go
@@ -1 +1 @@
-old line
+new line`,
			expected: map[string]map[int]bool{
				"helper.go": {1: true},
			},
		},
		{
			name: "Multiple files",
			rawDiff: `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -5,3 +5,4 @@
 line 5
+line 6 added
 line 7
diff --git a/b.go b/b.go
--- a/b.go
+++ b/b.go
@@ -20,2 +20,3 @@
 line 20
+line 21 added
 `,
			expected: map[string]map[int]bool{
				"a.go": {6: true},
				"b.go": {21: true},
			},
		},
		{
			name: "CRLF line endings, empty context lines, and hunk parse failure handling",
			rawDiff: "diff --git a/c.go b/c.go\r\n" +
				"--- a/c.go\r\n" +
				"+++ b/c.go\r\n" +
				"@@ -10,6 +10,7 @@\r\n" +
				" line 10\r\n" +
				"\r\n" +
				"+line 12 added\r\n" +
				" line 13\r\n" +
				"@@ invalid_hunk_header @@\r\n" +
				"+this line should not be marked modified\r\n" +
				"@@ -20,3 +20,4 @@\r\n" +
				" line 20\r\n" +
				"+line 21 added\r\n" +
				" line 22",
			expected: map[string]map[int]bool{
				"c.go": {12: true, 21: true},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mods := parser.ParseModifiedLines(tt.rawDiff)
			for file, expectedLines := range tt.expected {
				fileMods, ok := mods[file]
				if !ok {
					t.Errorf("file %s not found in modified lines", file)
					continue
				}
				for line, expectedVal := range expectedLines {
					if fileMods[line] != expectedVal {
						t.Errorf("expected line %d of %s to be modified=%t, got %t", line, file, expectedVal, fileMods[line])
					}
				}
			}
			// Verify that no extra lines or files were marked
			for file, fileMods := range mods {
				expectedFileMods, exists := tt.expected[file]
				if !exists {
					t.Errorf("unexpected file %s marked as modified", file)
					continue
				}
				for line, val := range fileMods {
					if val && !expectedFileMods[line] {
						t.Errorf("unexpected line %d of %s marked as modified", line, file)
					}
				}
			}
		})
	}
}

func TestFilterDiff(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name     string
		input    string
		wantKept []string // file names expected to be kept
		wantGone []string // file names expected to be removed
	}{
		{
			name:     "Lockfiles are excluded",
			input:    buildDiff("main.go", "go.sum", "package-lock.json", "yarn.lock", "pnpm-lock.yaml", "cargo.lock", "Gemfile.lock", "composer.lock", "poetry.lock"),
			wantKept: []string{"main.go"},
			wantGone: []string{"go.sum", "package-lock.json", "yarn.lock", "pnpm-lock.yaml", "cargo.lock", "Gemfile.lock", "composer.lock", "poetry.lock"},
		},
		{
			name:     "Generated Go files are excluded",
			input:    buildDiff("service.go", "service_mock.go", "schema_gen.go", "types.gen.go", "api_generated.go", "proto.generated.go", "proto.pb.go"),
			wantKept: []string{"service.go"},
			wantGone: []string{"service_mock.go", "schema_gen.go", "types.gen.go", "api_generated.go", "proto.generated.go", "proto.pb.go"},
		},
		{
			name:     "Binary and asset files are excluded",
			input:    buildDiff("index.ts", "logo.png", "icon.svg", "photo.jpg", "font.woff2", "bundle.min.js", "style.min.css", "source.map"),
			wantKept: []string{"index.ts"},
			wantGone: []string{"logo.png", "icon.svg", "photo.jpg", "font.woff2", "bundle.min.js", "style.min.css", "source.map"},
		},
		{
			name:     "Vendor and build directories are excluded",
			input:    buildDiff("app.go", "vendor/lib/util.go", "node_modules/pkg/index.js", "dist/bundle.js", "build/output.js", "coverage/lcov.info"),
			wantKept: []string{"app.go"},
			wantGone: []string{"vendor/lib/util.go", "node_modules/pkg/index.js", "dist/bundle.js", "build/output.js", "coverage/lcov.info"},
		},
		{
			name:     "Normal source files are kept",
			input:    buildDiff("main.go", "handler.go", "service.ts", "component.tsx"),
			wantKept: []string{"main.go", "handler.go", "service.ts", "component.tsx"},
			wantGone: []string{},
		},
		{
			name:     "Markdown and documentation files are excluded",
			input:    buildDiff("app.go", "README.md", "CHANGELOG.md", ".codesight/overview.md", "docs/plans/plan.md"),
			wantKept: []string{"app.go"},
			wantGone: []string{"README.md", "CHANGELOG.md", ".codesight/overview.md", "docs/plans/plan.md"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parser.FilterDiff(tt.input, nil, nil)
			for _, f := range tt.wantKept {
				if !strings.Contains(result, f) {
					t.Errorf("expected %q to be kept in filtered diff, but it was removed", f)
				}
			}
			for _, f := range tt.wantGone {
				if strings.Contains(result, f) {
					t.Errorf("expected %q to be excluded from filtered diff, but it was kept", f)
				}
			}
		})
	}
}

func TestFilterDiffCustomPaths(t *testing.T) {
	parser := NewParser()

	t.Run("Custom exclude paths are dropped on top of defaults", func(t *testing.T) {
		input := buildDiff("main.go", "internal/migrations/001_init.sql", "handler.go")
		result := parser.FilterDiff(input, []string{"migrations/"}, nil)
		if !strings.Contains(result, "main.go") || !strings.Contains(result, "handler.go") {
			t.Error("expected source files to be kept")
		}
		if strings.Contains(result, "migrations/") {
			t.Error("expected custom-excluded migrations path to be dropped")
		}
	})

	t.Run("Include paths act as a whitelist and bypass default exclusions", func(t *testing.T) {
		// docs/*.md would normally be excluded by default; the whitelist opts it
		// back in while dropping everything not matching the include patterns.
		input := buildDiff("main.go", "docs/guide.md", "internal/api/handler.go")
		result := parser.FilterDiff(input, nil, []string{"docs/", "internal/api/"})
		if !strings.Contains(result, "docs/guide.md") {
			t.Error("expected whitelisted docs file to be kept despite default exclusion")
		}
		if !strings.Contains(result, "internal/api/handler.go") {
			t.Error("expected whitelisted source file to be kept")
		}
		if strings.Contains(result, "main.go") {
			t.Error("expected non-whitelisted file to be dropped")
		}
	})

	t.Run("Custom exclude wins over include", func(t *testing.T) {
		input := buildDiff("internal/api/handler.go", "internal/api/handler_test.go")
		result := parser.FilterDiff(input, []string{"_test.go"}, []string{"internal/api/"})
		if !strings.Contains(result, "internal/api/handler.go") {
			t.Error("expected non-excluded whitelisted file to be kept")
		}
		if strings.Contains(result, "handler_test.go") {
			t.Error("expected custom exclude to win over include")
		}
	})
}

// buildDiff constructs a minimal synthetic diff containing the given file paths.
func buildDiff(files ...string) string {
	var sb strings.Builder
	for _, f := range files {
		sb.WriteString("diff --git a/" + f + " b/" + f + "\n")
		sb.WriteString("--- a/" + f + "\n")
		sb.WriteString("+++ b/" + f + "\n")
		sb.WriteString("@@ -1 +1 @@\n")
		sb.WriteString("-old\n")
		sb.WriteString("+new\n")
	}
	return sb.String()
}

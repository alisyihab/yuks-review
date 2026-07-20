package diff

import (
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
	rawDiff := `diff --git a/main.go b/main.go
index a1b2c3d..e5f6g7h 100644
--- a/main.go
+++ b/main.go
@@ -10,4 +10,6 @@ func main() {
 	fmt.Println("Line 10")
 diff --git a/go.sum b/go.sum
 index a1b2c3d..e5f6g7h 100644
 --- a/go.sum
 +++ b/go.sum
 @@ -1 +1 @@
 -old sum
 +new sum
 diff --git a/package-lock.json b/package-lock.json
 index a1b2c3d..e5f6g7h 100644
 --- a/package-lock.json
 +++ b/package-lock.json
 @@ -1 +1 @@
 -old lock
 +new lock
 diff --git a/lib/utils.go b/lib/utils.go
 index a1b2c3d..e5f6g7h 100644
 --- a/lib/utils.go
 +++ b/lib/utils.go
 @@ -10,4 +10,6 @@ func util() {
 	fmt.Println("util")`

	expected := `diff --git a/main.go b/main.go
index a1b2c3d..e5f6g7h 100644
--- a/main.go
+++ b/main.go
@@ -10,4 +10,6 @@ func main() {
 	fmt.Println("Line 10")
 diff --git a/lib/utils.go b/lib/utils.go
 index a1b2c3d..e5f6g7h 100644
 --- a/lib/utils.go
 +++ b/lib/utils.go
 @@ -10,4 +10,6 @@ func util() {
 	fmt.Println("util")`

	filtered := parser.FilterDiff(rawDiff)
	if filtered != expected {
		t.Errorf("expected filtered diff to be:\n%s\n\ngot:\n%s", expected, filtered)
	}
}

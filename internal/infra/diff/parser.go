package diff

import (
	"strconv"
	"strings"
)

type Parser struct{}

func NewParser() *Parser {
	return &Parser{}
}

func (p *Parser) ParseModifiedLines(diff string) map[string]map[int]bool {
	diff = strings.ReplaceAll(diff, "\r\n", "\n")
	modified := make(map[string]map[int]bool)
	lines := strings.Split(diff, "\n")
	currentFile := ""
	currentLine := 0

	for _, line := range lines {
		if strings.HasPrefix(line, "diff ") {
			currentFile = ""
			currentLine = 0
			continue
		}
		if strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "--- ") {
			currentLine = 0
			continue
		}
		if strings.HasPrefix(line, "+++ b/") {
			currentFile = strings.TrimPrefix(line, "+++ b/")
			modified[currentFile] = make(map[int]bool)
			currentLine = 0
			continue
		}
		if strings.HasPrefix(line, "@@ ") {
			currentLine = 0
			parts := strings.Split(line, " ")
			if len(parts) >= 3 && strings.HasPrefix(parts[2], "+") {
				subParts := strings.Split(strings.TrimPrefix(parts[2], "+"), ",")
				startLine, err := strconv.Atoi(subParts[0])
				if err == nil {
					currentLine = startLine
				}
			}
			continue
		}
		if currentFile == "" {
			continue
		}
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
			if currentLine > 0 {
				modified[currentFile][currentLine] = true
				currentLine++
			}
		} else if strings.HasPrefix(line, " ") || line == "" {
			if currentLine > 0 {
				currentLine++
			}
		}
	}

	return modified
}

// isExcludedFile reports whether a diff block header refers to a file
// that should be skipped by default to reduce token usage sent to the AI
// model. It covers: lockfiles, generated files, binary/asset files,
// vendor/dependency directories, and documentation.
func isExcludedFile(header string) bool {
	// Exact filename matches (lockfiles and known generated files)
	exactNames := []string{
		"go.sum",
		"package-lock.json",
		"yarn.lock",
		"pnpm-lock.yaml",
		"pnpm-lock.yml",
		"cargo.lock",
		"Gemfile.lock",
		"composer.lock",
		"poetry.lock",
		"packages.lock.json",
	}
	for _, name := range exactNames {
		if strings.HasSuffix(header, "/"+name) || strings.HasSuffix(header, " "+name) {
			return true
		}
	}

	// File extension matches (binary, asset, and generated file types)
	binaryAndAssetExts := []string{
		// Images
		".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico", ".webp", ".bmp",
		// Fonts
		".woff", ".woff2", ".ttf", ".eot",
		// Documents / data
		".pdf", ".xlsx", ".docx",
		// Compiled / binary
		".pb.go", ".pb.gw.go",
		// Minified
		".min.js", ".min.css",
		// Maps
		".map",
	}
	for _, ext := range binaryAndAssetExts {
		if strings.Contains(header, ext+" ") || strings.HasSuffix(header, ext) {
			return true
		}
	}

	// Generated Go file suffixes
	generatedSuffixes := []string{"_mock.go", "_gen.go", ".gen.go", "_generated.go", ".generated.go"}
	for _, suffix := range generatedSuffixes {
		if strings.Contains(header, suffix+" ") || strings.HasSuffix(header, suffix) {
			return true
		}
	}

	// Directory prefix matches (vendor, dependency, and documentation directories).
	// Git diff headers have the format "a/vendor/... b/vendor/...",
	// so we match the a/ prefix and any nested occurrence via /.
	excludedDirs := []string{
		"a/vendor/",
		"/vendor/",
		"a/node_modules/",
		"/node_modules/",
		"a/dist/",
		"/dist/",
		"a/build/",
		"/build/",
		"a/out/",
		"/out/",
		"a/coverage/",
		"/coverage/",
		// Auto-generated documentation and planning docs
		"a/.codesight/",
		"/.codesight/",
		"a/docs/",
		"/docs/",
	}
	for _, dir := range excludedDirs {
		if strings.Contains(header, dir) {
			return true
		}
	}

	// Markdown files (documentation, READMEs, changelogs)
	if strings.Contains(header, ".md ") || strings.HasSuffix(header, ".md") {
		return true
	}

	return false
}

// FilterDiff removes diff blocks that should not be sent to the AI model.
//
// When includePaths is non-empty the parser runs in whitelist mode: only
// blocks whose header matches one of includePaths are kept, and the built-in
// default exclusions are bypassed (the caller has taken explicit control).
// Otherwise the built-in default exclusions apply. In both modes any block
// matching excludePaths is dropped — a custom exclude always wins.
func (p *Parser) FilterDiff(diff string, excludePaths, includePaths []string) string {
	var kept []string
	blocks := strings.Split(diff, "diff --git ")
	for _, block := range blocks {
		if strings.TrimSpace(block) == "" {
			continue
		}
		lines := strings.SplitN(block, "\n", 2)
		header := lines[0]
		if keepBlock(header, excludePaths, includePaths) {
			kept = append(kept, "diff --git "+block)
		}
	}
	return strings.Join(kept, "")
}

// keepBlock decides whether a diff block with the given header survives
// filtering. See FilterDiff for the precedence rules.
func keepBlock(header string, excludePaths, includePaths []string) bool {
	if matchesAny(header, excludePaths) {
		return false
	}
	if len(includePaths) > 0 {
		return matchesAny(header, includePaths)
	}
	return !isExcludedFile(header)
}

// matchesAny reports whether header contains any of the given (non-empty)
// substring patterns.
func matchesAny(header string, patterns []string) bool {
	for _, pat := range patterns {
		if pat != "" && strings.Contains(header, pat) {
			return true
		}
	}
	return false
}

// estimateTokens provides a conservative token count estimate.
// Uses 1 token ≈ 4 characters, which is the standard approximation.
func estimateTokens(s string) int {
	return len(s) / 4
}

// ChunkDiff splits a filtered diff into multiple chunks, each staying
// under maxTokens. It splits along "diff --git" boundaries so each
// chunk contains complete file diffs. If a single file diff exceeds
// maxTokens, it is truncated to fit.
func (p *Parser) ChunkDiff(diff string, maxTokens int) []string {
	if estimateTokens(diff) <= maxTokens {
		return []string{diff}
	}

	blocks := strings.Split(diff, "diff --git ")
	var chunks []string
	currentChunk := ""

	for _, block := range blocks {
		if strings.TrimSpace(block) == "" {
			continue
		}
		fullBlock := "diff --git " + block

		// If a single file block is too large, truncate it
		if estimateTokens(fullBlock) > maxTokens {
			// Flush current chunk first
			if strings.TrimSpace(currentChunk) != "" {
				chunks = append(chunks, currentChunk)
				currentChunk = ""
			}
			// Truncate to fit within budget (leave room for prompt overhead)
			maxChars := maxTokens * 4
			truncated := fullBlock[:maxChars] + "\n... [truncated due to size]\n"
			chunks = append(chunks, truncated)
			continue
		}

		// Check if adding this block would exceed the budget
		if estimateTokens(currentChunk+fullBlock) > maxTokens {
			if strings.TrimSpace(currentChunk) != "" {
				chunks = append(chunks, currentChunk)
			}
			currentChunk = fullBlock
		} else {
			currentChunk += fullBlock
		}
	}

	if strings.TrimSpace(currentChunk) != "" {
		chunks = append(chunks, currentChunk)
	}

	return chunks
}

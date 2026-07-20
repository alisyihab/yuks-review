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

func (p *Parser) FilterDiff(diff string) string {
	var kept []string
	blocks := strings.Split(diff, "diff --git ")
	for _, block := range blocks {
		if strings.TrimSpace(block) == "" {
			continue
		}
		lines := strings.SplitN(block, "\n", 2)
		header := lines[0]

		exclude := false
		excludedFiles := []string{"go.sum", "package-lock.json", "yarn.lock", "pnpm-lock.yaml", "cargo.lock"}
		for _, ext := range excludedFiles {
			if strings.Contains(header, " "+ext) || strings.Contains(header, "/"+ext) {
				exclude = true
				break
			}
		}
		if !exclude {
			kept = append(kept, "diff --git "+block)
		}
	}
	return strings.Join(kept, "")
}

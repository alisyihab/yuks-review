package domain

import (
	"fmt"
	"strings"
)

const (
	RecommendationApprove        = "approve"
	RecommendationComment        = "comment"
	RecommendationRequestChanges = "request_changes"
)

// ReviewSummary is the aggregate, PR-level view over a set of findings.
// Unlike individual findings (which come from the AI), the summary is
// computed deterministically in Go so it stays consistent across diff
// chunks and AI providers, and can't be hallucinated.
type ReviewSummary struct {
	Overall        string
	Recommendation string
	Score          int

	Critical int
	High     int
	Medium   int
	Low      int
	Info     int

	Categories map[Category]int

	OverallComment string
}

// BuildSummary aggregates a set of accepted findings into a PR-level summary.
func BuildSummary(comments []AIComment) ReviewSummary {
	s := ReviewSummary{Categories: make(map[Category]int)}

	for _, c := range comments {
		switch c.Severity {
		case SeverityCritical:
			s.Critical++
		case SeverityHigh:
			s.High++
		case SeverityMedium:
			s.Medium++
		case SeverityLow:
			s.Low++
		case SeverityInfo:
			s.Info++
		}
		if c.Category != "" {
			s.Categories[c.Category]++
		}
	}

	s.Score = 100 - (s.Critical*SeverityCritical.weight() +
		s.High*SeverityHigh.weight() +
		s.Medium*SeverityMedium.weight() +
		s.Low*SeverityLow.weight() +
		s.Info*SeverityInfo.weight())
	s.Score = max(s.Score, 0)

	switch {
	case s.Critical > 0:
		s.Overall = "poor"
	case s.Score >= 90:
		s.Overall = "excellent"
	case s.Score >= 75:
		s.Overall = "good"
	case s.Score >= 50:
		s.Overall = "needs_attention"
	default:
		s.Overall = "poor"
	}

	switch {
	case s.Critical > 0 || s.High > 0:
		s.Recommendation = RecommendationRequestChanges
	case s.Medium > 0 || s.Low > 0 || s.Info > 0:
		s.Recommendation = RecommendationComment
	default:
		s.Recommendation = RecommendationApprove
	}

	s.OverallComment = buildOverallComment(s)

	return s
}

func buildOverallComment(s ReviewSummary) string {
	total := s.Critical + s.High + s.Medium + s.Low + s.Info
	if total == 0 {
		return "No significant issues found. This PR looks ready to merge."
	}

	var parts []string
	for _, p := range []struct {
		label string
		n     int
	}{
		{"critical", s.Critical},
		{"high", s.High},
		{"medium", s.Medium},
		{"low", s.Low},
		{"info", s.Info},
	} {
		if p.n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", p.n, p.label))
		}
	}

	msg := fmt.Sprintf("Found %s severity finding(s).", joinWithAnd(parts))
	if s.Critical > 0 || s.High > 0 {
		msg += " Please address the critical/high severity issues before merging."
	} else {
		msg += " No blocking issues; consider addressing the remaining suggestions when convenient."
	}
	return msg
}

func joinWithAnd(parts []string) string {
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	default:
		var b strings.Builder
		b.WriteString(parts[0])
		for _, p := range parts[1 : len(parts)-1] {
			b.WriteString(", ")
			b.WriteString(p)
		}
		b.WriteString(" and ")
		b.WriteString(parts[len(parts)-1])
		return b.String()
	}
}

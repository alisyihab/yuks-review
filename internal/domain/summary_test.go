package domain

import "testing"

func TestBuildSummary(t *testing.T) {
	t.Run("No findings recommends approve", func(t *testing.T) {
		s := BuildSummary(nil)
		if s.Recommendation != RecommendationApprove {
			t.Errorf("expected approve, got %s", s.Recommendation)
		}
		if s.Score != 100 || s.Overall != "excellent" {
			t.Errorf("expected perfect score/excellent, got %+v", s)
		}
	})

	t.Run("Critical finding forces request_changes and poor", func(t *testing.T) {
		s := BuildSummary([]AIComment{
			{Severity: SeverityCritical, Category: CategorySecurity},
		})
		if s.Recommendation != RecommendationRequestChanges {
			t.Errorf("expected request_changes, got %s", s.Recommendation)
		}
		if s.Overall != "poor" {
			t.Errorf("expected poor, got %s", s.Overall)
		}
		if s.Critical != 1 {
			t.Errorf("expected 1 critical, got %d", s.Critical)
		}
	})

	t.Run("High finding forces request_changes", func(t *testing.T) {
		s := BuildSummary([]AIComment{
			{Severity: SeverityHigh, Category: CategoryBug},
		})
		if s.Recommendation != RecommendationRequestChanges {
			t.Errorf("expected request_changes, got %s", s.Recommendation)
		}
	})

	t.Run("Only medium/low/info recommends comment", func(t *testing.T) {
		s := BuildSummary([]AIComment{
			{Severity: SeverityMedium, Category: CategoryPerformance},
			{Severity: SeverityLow, Category: CategoryReadability},
			{Severity: SeverityInfo, Category: CategoryTesting},
		})
		if s.Recommendation != RecommendationComment {
			t.Errorf("expected comment, got %s", s.Recommendation)
		}
		if s.Medium != 1 || s.Low != 1 || s.Info != 1 {
			t.Errorf("unexpected counts: %+v", s)
		}
		if s.Categories[CategoryPerformance] != 1 || s.Categories[CategoryReadability] != 1 || s.Categories[CategoryTesting] != 1 {
			t.Errorf("unexpected category tally: %+v", s.Categories)
		}
	})

	t.Run("Score never goes below zero", func(t *testing.T) {
		var comments []AIComment
		for i := 0; i < 10; i++ {
			comments = append(comments, AIComment{Severity: SeverityCritical, Category: CategoryBug})
		}
		s := BuildSummary(comments)
		if s.Score != 0 {
			t.Errorf("expected score clamped to 0, got %d", s.Score)
		}
	})
}

func TestSeverityValid(t *testing.T) {
	valid := []Severity{SeverityCritical, SeverityHigh, SeverityMedium, SeverityLow, SeverityInfo}
	for _, s := range valid {
		if !s.Valid() {
			t.Errorf("expected %s to be valid", s)
		}
	}
	if Severity("bogus").Valid() {
		t.Error("expected unknown severity to be invalid")
	}
}

func TestCategoryValid(t *testing.T) {
	for _, c := range AllCategories {
		if !c.Valid() {
			t.Errorf("expected %s to be valid", c)
		}
	}
	if Category("bogus").Valid() {
		t.Error("expected unknown category to be invalid")
	}
}

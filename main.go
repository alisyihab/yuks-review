package main

import (
	"fmt"
	"os"
	"time"

	"github.com/senvia/senvia-reviewer/internal/infra/ai"
	"github.com/senvia/senvia-reviewer/internal/infra/config"
	"github.com/senvia/senvia-reviewer/internal/infra/diff"
	"github.com/senvia/senvia-reviewer/internal/infra/github"
	"github.com/senvia/senvia-reviewer/internal/usecase"
)

func main() {
	fmt.Println("Starting Senvia AI Reviewer (Clean Architecture)...")

	configLoader := config.NewEnvLoader()
	diffParser := diff.NewParser()
	aiClient := ai.NewGroqClient("", 30*time.Second, 3, 2*time.Second)
	githubClient := github.NewClient("", 15*time.Second)

	uc := usecase.NewReviewUseCase(configLoader, diffParser, aiClient, githubClient)

	if err := uc.Execute(); err != nil {
		fmt.Printf("Execution failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Senvia AI Reviewer completed successfully!")
}

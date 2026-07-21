package main

import (
	"fmt"
	"os"
	"time"

	"github.com/alisyihab/yuks-review/internal/infra/ai"
	"github.com/alisyihab/yuks-review/internal/infra/config"
	"github.com/alisyihab/yuks-review/internal/infra/diff"
	"github.com/alisyihab/yuks-review/internal/infra/github"
	"github.com/alisyihab/yuks-review/internal/usecase"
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

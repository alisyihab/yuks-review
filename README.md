<div align="center">

# 🤖 Senvia AI Reviewer

**Automated AI-powered code review for your Pull Requests**

[![GitHub Action](https://img.shields.io/badge/GitHub_Action-v1-2088FF?logo=github-actions&logoColor=white)](https://github.com/saranahq/senvia-reviewer)
[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Powered by Groq](https://img.shields.io/badge/Powered_by-Groq-F55036?logo=data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMjQiIGhlaWdodD0iMjQiPjwvc3ZnPg==)](https://groq.com)

*Catch bugs, security holes, and design problems before they hit production.*

</div>

---

## ✨ Features

- 🔍 **AI Code Review** — Analyzes your PR diff using Llama 3.3 70B via Groq for bugs, security issues, and structural problems
- 🚦 **Severity & Category Classification** — Every finding is tagged with a severity (`critical`/`high`/`medium`/`low`/`info`), a category (security, bug, performance, etc.), and a confidence score
- 📊 **PR Review Summary** — Posts a single review-level summary with a health score, an overall recommendation (`approve`/`comment`/`request_changes`), and a severity/category breakdown
- 🎚️ **Confidence Filtering** — Drops low-confidence findings (below `min-confidence`) so only high-signal issues get reported
- 📝 **Inline Comments** — Posts review comments directly on the relevant lines in your PR, badged with severity/category
- 🧹 **Smart Deduplication** — Skips posting comments that already exist on the same line with identical content
- ♻️ **Auto-Resolve & Reopen** — Marks bot review threads as resolved once their issue is fixed (or no longer reproduced), and reopens a resolved thread if the issue comes back — history is preserved instead of deleted
- 📦 **Diff Chunking** — Splits large diffs into token-safe chunks to handle PRs of any size
- 🚫 **Noise Filtering** — Excludes lockfiles, generated code, binary assets, vendor directories, documentation, and markdown files
- 🎯 **Hallucination Guard** — Filters out AI comments on lines that weren't actually modified
- 🌐 **Configurable Reviews** — Set the comment `language`, append project-specific `review-instructions`, tune `temperature`, control which paths are reviewed (`exclude-paths` / `include-paths`), and size the diff budget (`max-diff-tokens`)
- 🔁 **Resilient Requests** — Automatically retries transient Groq failures (rate limits & 5xx) with backoff

## 🚀 Quick Start

Add this workflow to your repository at `.github/workflows/ai-review.yml`:

```yaml
name: AI Pull Request Reviewer

on:
  pull_request:
    types: [opened, synchronize]

permissions:
  contents: read
  pull-requests: write

jobs:
  review:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout
        uses: actions/checkout@v4

      - name: Run AI Code Reviewer
        uses: saranahq/senvia-reviewer@v1
        with:
          groq-api-key: ${{ secrets.GROQ_API_KEY }}
```

That's it! Every PR will now get an AI-powered code review. 🎉

## ⚙️ Configuration

### Inputs

| Input | Description | Required | Default |
|-------|-------------|----------|---------|
| `groq-api-key` | Your [Groq API Key](https://console.groq.com/keys) | ✅ | — |
| `github-token` | GitHub token for posting reviews | ❌ | `${{ github.token }}` |
| `ai-model` | Groq model to use | ❌ | `llama-3.3-70b-versatile` |
| `language` | Language for review comments — a code (`en`, `id`) or a full name (e.g. `Japanese`) | ❌ | `en` |
| `review-instructions` | Extra project-specific guidelines appended to the reviewer's system prompt | ❌ | — |
| `temperature` | Sampling temperature (`0`–`2`); lower is more deterministic and keeps deduplication stable | ❌ | `0` |
| `exclude-paths` | Extra path patterns to exclude, on top of the built-in defaults (comma or newline separated) | ❌ | — |
| `include-paths` | Whitelist — if set, only matching files are reviewed and the built-in exclusions are bypassed (comma or newline separated) | ❌ | — |
| `max-diff-tokens` | Maximum estimated tokens of diff content per AI request chunk | ❌ | `8000` |
| `min-confidence` | Minimum AI-reported confidence (`0`–`100`) required for a finding to be reported | ❌ | `75` |

### Example with Custom Model

```yaml
- name: Run AI Code Reviewer
  uses: saranahq/senvia-reviewer@v1
  with:
    groq-api-key: ${{ secrets.GROQ_API_KEY }}
    github-token: ${{ secrets.GITHUB_TOKEN }}
    ai-model: llama-3.1-8b-instant
```

### Example with Language & Custom Instructions

```yaml
- name: Run AI Code Reviewer
  uses: saranahq/senvia-reviewer@v1
  with:
    groq-api-key: ${{ secrets.GROQ_API_KEY }}
    language: id
    temperature: 0
    review-instructions: |
      Prioritize security issues and SQL injection.
      Flag any missing error handling in Go code.
```

### Example Review Summary

Every review submission includes a summary like this as the top-level GitHub review comment, alongside the inline, severity-badged findings:

```
🤖 Senvia AI Review Summary

Score: ★★★★☆ (91/100)
Overall: Good
Recommendation: 💬 Comment

Findings
- 🔴 Critical: 0
- 🟠 High: 1
- 🟡 Medium: 2
- 🔵 Low: 1
- 💡 Info: 0

Categories
- Security (1)
- Performance (1)
- Maintainability (2)

Overall Assessment
Found 1 high, 2 medium and 1 low severity finding(s). Please address the
critical/high severity issues before merging.
```

### Getting a Groq API Key

1. Go to [console.groq.com](https://console.groq.com)
2. Sign up or log in
3. Navigate to **API Keys** and create a new key
4. Add it as `GROQ_API_KEY` in your repository's **Settings → Secrets and variables → Actions**

## 🏗️ Architecture

Built with **Clean Architecture** principles in Go:

```
.
├── main.go                         # Entry point
├── action.yml                      # GitHub Action definition
└── internal/
    ├── domain/                     # Core types & interfaces
    │   ├── config.go               # Config struct
    │   ├── review.go              # AIComment, DiffParser, GitHubClient interfaces
    │   └── summary.go             # ReviewSummary + PR-level score/recommendation
    ├── infra/                      # Infrastructure implementations
    │   ├── ai/
    │   │   └── groq.go            # Groq API client
    │   ├── config/
    │   │   └── env.go             # Environment variable loader
    │   ├── diff/
    │   │   └── parser.go          # Diff parser, filter & chunker
    │   └── github/
    │       └── client.go          # GitHub API client
    └── usecase/
        └── review.go              # Review orchestration logic
```

## 🔄 Review Flow

```
PR Opened / Push
       │
       ▼
┌─────────────────┐
│  Fetch PR Diff   │
└───────┬─────────┘
        │
        ▼
┌─────────────────┐     Excluded:
│  Filter Diff     │───→ lockfiles, binaries, docs,
└───────┬─────────┘     vendor, .codesight/, .md
        │
        ▼
┌─────────────────┐
│  Chunk Diff      │───→ Split into token-safe chunks (max-diff-tokens)
└───────┬─────────┘
        │
        ▼
┌─────────────────┐
│  AI Review       │───→ Groq Llama 3.3 70B per chunk
└───────┬─────────┘
        │
        ▼
┌─────────────────┐
│ Hallucination    │───→ Drop comments on unmodified lines
│ Filter           │
└───────┬─────────┘
        │
        ▼
┌─────────────────┐
│ Confidence &     │───→ Drop findings below min-confidence or with an
│ Schema Filter    │     invalid severity/category
└───────┬─────────┘
        │
        ▼
┌─────────────────┐
│ Fetch Existing   │───→ Get bot review threads via GraphQL
│ Threads          │     (paginated, includes resolved state)
└───────┬─────────┘
        │
   ┌────┴────┐
   │         │
   ▼         ▼
┌──────┐  ┌────────────┐
│Dedup │  │Reconcile   │
│      │  │• resolve   │──→ issue fixed / no longer reproduced
│Skip  │  │  outdated  │
│dupes │  │• reopen    │──→ resolved thread whose issue regressed
└──┬───┘  │  regressed │
   │      └────────────┘
   ▼
┌─────────────────┐
│ Build Summary    │───→ Score, overall rating, recommendation,
│                  │     severity/category breakdown
└───────┬─────────┘
        │
        ▼
┌─────────────────┐
│ Submit Review    │───→ Unique, valid inline comments +
│                  │     the summary as the review body
└─────────────────┘
```

## 📋 Excluded Files

The following are automatically excluded from review to save tokens and reduce noise:

| Category | Examples |
|----------|----------|
| **Lockfiles** | `go.sum`, `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `Cargo.lock`, `composer.lock` |
| **Binary & Assets** | `.png`, `.jpg`, `.svg`, `.woff`, `.pdf`, `.xlsx` |
| **Generated Code** | `*_mock.go`, `*_gen.go`, `*.pb.go`, `*.min.js`, `*.min.css` |
| **Vendor / Deps** | `vendor/`, `node_modules/`, `dist/`, `build/`, `out/` |
| **Documentation** | `.codesight/`, `docs/`, `*.md` |

Customize this with `exclude-paths` (add more patterns) or `include-paths` (whitelist — only matching files are reviewed, and the defaults above are bypassed so you can, for example, opt documentation back in):

```yaml
- uses: saranahq/senvia-reviewer@v1
  with:
    groq-api-key: ${{ secrets.GROQ_API_KEY }}
    exclude-paths: |
      internal/migrations/
      testdata/
    max-diff-tokens: 12000
```

## 🧪 Running Tests

```bash
go test ./...
```

## 📄 License

This project is licensed under the MIT License — see the [LICENSE](LICENSE) file for details.

## 👤 Author

**alisyihab** — [@alisyihab](https://github.com/alisyihab)

---

<div align="center">

Made with ❤️ by [Senvia](https://github.com/saranahq)

</div>

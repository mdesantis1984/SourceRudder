package search

import (
	"strings"
)

// Planner classifies the intent of a query. Intent classification is the
// only planner capability a tool still reaches: the MCP search handlers
// surface it as the "intent: ..." response warning, which is part of the
// wire contract. The former SearchPlan (source selection, timeRange,
// maxResults, priority, strategy) was computed but never read by any tool
// and has been removed.
type Planner struct{}

func NewPlanner() *Planner {
	return &Planner{}
}

func (p *Planner) ClassifyIntent(query string) string {
	lower := strings.ToLower(query)

	intentScores := map[string]int{
		"technical": 0,
		"academic":  0,
		"code":      0,
		"news":      0,
	}

	technicalKeywords := []string{"api", "error", "bug", "code", "function", "class", "debug", "sdk", "library", "framework", "module", "package", "dependency", "install", "config", "docker", "kubernetes", "deploy", "ci/cd", "pipeline", "database", "query", "sql", "nosql", "cache", "queue", "message"}
	academicKeywords := []string{"paper", "research", "study", "academic", "journal", "conference", "publication", "citation", "doi", "arxiv", "preprint", "thesis", "dissertation", "abstract", "methodology", "results", "conclusion"}
	codeKeywords := []string{"github", "repo", "stackoverflow", "npm", "pypi", "nuget", "crates.io", "packagist", "gem", "pip", "npmjs", "stackoverflow.com", "repository", "commit", "branch", "pull request", "issue", "stack trace", "exception", "runtime"}
	newsKeywords := []string{"news", "latest", "today", "breaking", "announcement", "release", "launch", "update", "recent", "trending", "viral", "headline"}
	youtubeKeywords := []string{"youtube", "video", "tutorial", "watch", "channel", "invidious"}
	packageKeywords := []string{"nuget", "npm", "pypi", "pip", "gem", "cargo", "maven", "gradle", "packagist", "crates"}

	for _, kw := range technicalKeywords {
		if strings.Contains(lower, kw) {
			intentScores["technical"]++
		}
	}
	for _, kw := range academicKeywords {
		if strings.Contains(lower, kw) {
			intentScores["academic"]++
		}
	}
	for _, kw := range codeKeywords {
		if strings.Contains(lower, kw) {
			intentScores["code"]++
		}
	}
	for _, kw := range newsKeywords {
		if strings.Contains(lower, kw) {
			intentScores["news"]++
		}
	}
	for _, kw := range youtubeKeywords {
		if strings.Contains(lower, kw) {
			intentScores["video"]++
		}
	}
	for _, kw := range packageKeywords {
		if strings.Contains(lower, kw) {
			intentScores["package"]++
		}
	}

	maxScore := 0
	selectedIntent := "general"
	for intent, score := range intentScores {
		if score > maxScore {
			maxScore = score
			selectedIntent = intent
		}
	}

	return selectedIntent
}

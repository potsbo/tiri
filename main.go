package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const usage = `tiri - Track It, Reflect, Improve

Usage:
  tiri <command> [options]

Commands:
  graph   Show contribution graph
  list    Show daily activity list

Options:
  Repository defaults to <github-user>/log.
  Override with TIRI_REPO env var or pass owner/repo as argument.
  GitHub user is detected from "gh api user" or TIRI_USER env var.
  GitHub token is read from GITHUB_TOKEN, GH_TOKEN, or "gh auth token".
`

func resolveToken() string {
	if t := os.Getenv("GITHUB_TOKEN"); t != "" {
		return t
	}
	if t := os.Getenv("GH_TOKEN"); t != "" {
		return t
	}
	out, err := exec.Command("gh", "auth", "token").Output()
	if err == nil {
		return strings.TrimSpace(string(out))
	}
	return ""
}

func resolveUser() string {
	if u := os.Getenv("TIRI_USER"); u != "" {
		return u
	}
	out, err := exec.Command("gh", "api", "user", "--jq", ".login").Output()
	if err == nil {
		if u := strings.TrimSpace(string(out)); u != "" {
			return u
		}
	}
	return ""
}

func resolveRepo(args []string) (owner, repo string, err error) {
	var slug string
	if len(args) > 0 {
		slug = args[0]
	} else {
		slug = os.Getenv("TIRI_REPO")
	}
	if slug == "" {
		user := resolveUser()
		if user == "" {
			return "", "", fmt.Errorf("could not detect GitHub user; pass owner/repo as argument, set TIRI_REPO, or set TIRI_USER")
		}
		return user, "log", nil
	}
	parts := strings.SplitN(slug, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid repository format %q; expected owner/repo", slug)
	}
	return parts[0], parts[1], nil
}

var subcommands = map[string]bool{
	"graph": true,
	"list":  true,
}

func main() {
	cmd := "graph"
	rest := os.Args[1:]

	if len(rest) > 0 && subcommands[rest[0]] {
		cmd = rest[0]
		rest = rest[1:]
	}

	owner, repo, err := resolveRepo(rest)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	token := resolveToken()
	issues, err := fetchClosedIssues(owner, repo, token)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	groups, labels := groupByLabel(issues)

	switch cmd {
	case "graph":
		runGraph(groups, labels)
	case "list":
		runList(groups, labels)
	}
}

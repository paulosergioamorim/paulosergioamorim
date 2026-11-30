package main

import (
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAggregateExcludesAndGroups(t *testing.T) {
	totals := map[string]int64{
		"Go":               600,
		"C":                300,
		"Python":           60,
		"Lua":              40,
		"Jupyter Notebook": 100000,
	}
	got := aggregate(totals, parseExclude("jupyter notebook"), 2)
	if len(got) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(got))
	}
	if got[0].Name != "Go" || got[1].Name != "C" || got[2].Name != "Other" {
		t.Fatalf("unexpected order: %+v", got)
	}
	if math.Abs(got[0].Pct-60) > 1e-9 || math.Abs(got[2].Pct-10) > 1e-9 {
		t.Fatalf("unexpected percentages: %+v", got)
	}
}

func TestAggregateEmpty(t *testing.T) {
	if got := aggregate(map[string]int64{"HTML": 5}, parseExclude("html"), 6); got != nil {
		t.Fatalf("expected nil, got %+v", got)
	}
}

func TestRenderEscapesNames(t *testing.T) {
	svg := render("a & b", stats{}, rank(stats{}), []entry{{Name: "<x>", Bytes: 1, Pct: 100}})
	if strings.Contains(svg, "<x>") || strings.Contains(svg, "a & b") {
		t.Fatalf("names were not escaped: %s", svg)
	}
}

func TestRankLevels(t *testing.T) {
	if g := rank(stats{}); g.Level != "C" || math.Abs(g.Percentile-100) > 1e-9 {
		t.Fatalf("empty profile: %+v", g)
	}
	top := stats{Stars: 1e6, Commits: 1e5, PRs: 1e5, Issues: 1e5, Reviews: 1e5, Followers: 1e6}
	if g := rank(top); g.Level != "A+" {
		t.Fatalf("top profile: %+v", g)
	}
	mid := stats{Stars: 50, Commits: 250, PRs: 50, Issues: 25, Reviews: 2, Followers: 10}
	if g := rank(mid); g.Level != "B+" || math.Abs(g.Percentile-50) > 1e-9 {
		t.Fatalf("median profile: %+v", g)
	}
}

func TestStatsParsesGraphQL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/graphql" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`{"data":{"viewer":{"followers":{"totalCount":3},"pullRequests":{"totalCount":37},"issues":{"totalCount":12},"repositoriesContributedTo":{"totalCount":9},"contributionsCollection":{"totalCommitContributions":612,"totalPullRequestReviewContributions":4}}}}`))
	}))
	defer srv.Close()
	c := &client{base: srv.URL, token: "x", http: srv.Client()}
	got, err := c.stats()
	if err != nil {
		t.Fatal(err)
	}
	want := stats{Commits: 612, PRs: 37, Issues: 12, Reviews: 4, Followers: 3, Contributed: 9}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestStatsReportsGraphQLErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"message":"bad credentials"}]}`))
	}))
	defer srv.Close()
	c := &client{base: srv.URL, token: "x", http: srv.Client()}
	if _, err := c.stats(); err == nil || !strings.Contains(err.Error(), "bad credentials") {
		t.Fatalf("expected graphql error, got %v", err)
	}
}

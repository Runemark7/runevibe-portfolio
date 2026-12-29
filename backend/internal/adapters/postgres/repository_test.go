package postgres

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/runemark7/runevibe-portfolio/backend/internal/domain"
	"github.com/runemark7/runevibe-portfolio/backend/internal/ports"
)

func TestSeedMatchesPortfolioRules(t *testing.T) {
	repo := openSeeded(t)
	ctx := context.Background()

	projects, err := repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 4 {
		t.Fatalf("projects = %d, want 4", len(projects))
	}
	wantOrder := []string{"riksdagskollen", "paper-trading-bot", "dealradar", "halmstad-homes"}
	for i, slug := range wantOrder {
		if projects[i].Slug != slug {
			t.Fatalf("project %d = %s, want %s", i, projects[i].Slug, slug)
		}
		if err := projects[i].Validate(); err != nil {
			t.Fatalf("%s: %v", slug, err)
		}
		if projects[i].SortOrder != i+1 {
			t.Fatalf("%s sort order = %d, want %d", slug, projects[i].SortOrder, i+1)
		}
	}
	if projects[3].Kind != domain.KindSmaller {
		t.Fatalf("halmstad kind = %s", projects[3].Kind)
	}
	if projects[0].Kind != domain.KindFlagship {
		t.Fatalf("flagship = %s", projects[0].Kind)
	}
	if projects[2].RepoURL != nil || projects[2].LiveURL != nil {
		t.Fatal("DealRadar must not expose a repository or a live URL")
	}
	assertDealRadarRetired(t, projects[2])
	if projects[3].RepoURL != nil {
		t.Fatal("private projects must not expose a repository URL")
	}
	if projects[1].Credit == nil || projects[1].Credit.License != "MIT" {
		t.Fatalf("paper trading credit: %+v", projects[1].Credit)
	}
	if projects[1].RepoURL == nil || *projects[1].RepoURL != "https://github.com/Runemark7/paper-trading-bot" {
		t.Fatalf("paper trading repository: %v", projects[1].RepoURL)
	}
	if projects[1].LiveURL == nil || *projects[1].LiveURL != "https://trading.runevibe.se" {
		t.Fatalf("paper trading live URL: %v", projects[1].LiveURL)
	}
	assertPaperTrading(t, projects[1], paperTradingLibrary251)

	var votes string
	for _, fact := range projects[0].Facts {
		if fact.Label == "Individual member votes" {
			votes = fact.Value
		}
	}
	if votes != "3,957,311 as of 2026-10-24 (about 4 million)" {
		t.Fatalf("vote fact = %q", votes)
	}
	if got := factValue(projects[0], "Ingestion"); got != ingestionHourly {
		t.Fatalf("ingestion fact = %q", got)
	}
	if strings.Contains(projects[0].Body, "complete history") {
		t.Fatal("vote history must not be described as complete")
	}
	if !strings.Contains(projects[0].Body, "votes sync hourly") || !strings.Contains(projects[0].Body, "within about an hour") || !strings.Contains(projects[0].Body, "rest of ingestion runs daily") || !strings.Contains(projects[0].Body, "freshness alerting") || !strings.Contains(projects[0].Body, "2002/03") {
		t.Fatalf("riksdagskollen body missing ingestion wording: %s", projects[0].Body)
	}
	if !strings.Contains(projects[0].Body, "party comparison") {
		t.Fatalf("riksdagskollen body missing party comparison: %s", projects[0].Body)
	}
	if !strings.Contains(projects[0].Body, "vote agreement matrix") {
		t.Fatalf("riksdagskollen body missing vote agreement matrix: %s", projects[0].Body)
	}
	if !strings.Contains(projects[0].Body, "party-line rebels") {
		t.Fatalf("riksdagskollen body missing party-line rebels: %s", projects[0].Body)
	}
	if !strings.Contains(projects[0].Body, "topic index") {
		t.Fatalf("riksdagskollen body missing topic index: %s", projects[0].Body)
	}
	if !strings.Contains(projects[0].Body, "Upcoming decisions") || !strings.Contains(projects[0].Body, "For schools") {
		t.Fatalf("riksdagskollen body missing upcoming decisions or schools section: %s", projects[0].Body)
	}
	if !strings.Contains(projects[0].Body, "/rambeslutet") || !strings.Contains(projects[0].Body, "FiU1") {
		t.Fatalf("riksdagskollen body missing the budget framework page: %s", projects[0].Body)
	}
	if !strings.Contains(projects[0].Body, "/samhallsproblem") || !strings.Contains(projects[0].Body, "no verdicts") {
		t.Fatalf("riksdagskollen body missing the Samhällsproblem section: %s", projects[0].Body)
	}
	if !strings.Contains(projects[0].Body, "/euron") || !strings.Contains(projects[0].Body, "neither a Riksdag decision nor a promise") {
		t.Fatalf("riksdagskollen body missing the Euron fact card: %s", projects[0].Body)
	}
	if !strings.Contains(projects[0].Body, "what members said on X") || !strings.Contains(projects[0].Body, "only after the reader clicks") {
		t.Fatalf("riksdagskollen body missing the X statements copy: %s", projects[0].Body)
	}
	for _, phrase := range []string{"/tidslinje/elskatt", "1993 to 2027", "Skatteverket", "Nord Pool", "ME0002", "/utskottsinitiativ", "Okabe–Ito", "/hetaste-fragorna/<slug>", "never calls Riksdagen live", "holds no AI API key"} {
		if !strings.Contains(projects[0].Body, phrase) {
			t.Fatalf("riksdagskollen body missing %q: %s", phrase, projects[0].Body)
		}
	}
	if projects[0].Name != "Riksdagsloggen" || projects[0].LiveURL == nil || *projects[0].LiveURL != "https://riksdagsloggen.se" {
		t.Fatalf("riksdagskollen name/live URL = %q / %v", projects[0].Name, projects[0].LiveURL)
	}
	if _, err := repo.ProjectBySlug(ctx, "warehouse"); !errors.Is(err, ports.ErrNotFound) {
		t.Fatalf("warehouse must not be featured: %v", err)
	}
	profile, err := repo.Profile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(profile.Summary), "pixel-art") {
		t.Fatalf("profile still mentions warehouse: %s", profile.Summary)
	}
	if profile.Summary != mainProjectSummary {
		t.Fatalf("profile summary does not frame Riksdagsloggen as the main project: %s", profile.Summary)
	}

	skills, err := repo.Skills(ctx)
	if err != nil {
		t.Fatal(err)
	}
	bySlug := map[string]domain.Skill{}
	for _, skill := range skills {
		bySlug[skill.Slug] = skill
	}
	goSkill := domain.ProficiencyFor(bySlug["go"])
	if !goSkill.UsedOften || goSkill.ProjectCount != 2 {
		t.Fatalf("go proficiency: %+v", goSkill)
	}
	arch := domain.ProficiencyFor(bySlug["arch"])
	if err := bySlug["arch"].Validate(); err != nil {
		t.Fatal(err)
	}
	if arch.UsedOften || arch.ProjectCount != 0 || bySlug["arch"].Basis != domain.BasisDailyDriver {
		t.Fatalf("arch proficiency: %+v", arch)
	}
	counts := map[string]int{
		"typescript-react": 4,
		"python":           2,
		"postgresql":       3,
		"docker":           3,
		"github-actions":   3,
		"k3s":              4,
		"helm":             4,
		"argocd":           4,
		"cert-manager":     3,
		"openapi":          2,
		"llm":              2,
		"hexagonal":        1,
		"n8n":              1,
	}
	for slug, want := range counts {
		got := domain.ProficiencyFor(bySlug[slug])
		if got.ProjectCount != want {
			t.Fatalf("%s project count = %d, want %d", slug, got.ProjectCount, want)
		}
	}
	for _, skill := range skills {
		for _, usage := range skill.Usages {
			if usage.ProjectSlug == "warehouse" {
				t.Fatalf("%s still links to warehouse", skill.Slug)
			}
		}
	}
	if strings.Contains(bySlug["llm"].Summary, "labelling") {
		t.Fatalf("llm summary still describes warehouse labelling: %s", bySlug["llm"].Summary)
	}

	workflow, err := repo.Workflow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(workflow.Agents) != 8 || len(workflow.Steps) != 5 {
		t.Fatalf("workflow agents=%d steps=%d", len(workflow.Agents), len(workflow.Steps))
	}
	for i, agent := range workflow.Agents {
		if agent.Slug == "warehouse" || agent.SortOrder != i+1 {
			t.Fatalf("agent %d: %+v", i, agent)
		}
	}
	assertDemocracyTracker(t, workflow.Agents, "Riksdagsloggen")
	assertAgentTeamFlow(t, repo, true)

	missing, err := repo.ProjectBySlug(ctx, "not-a-project")
	if !errors.Is(err, ports.ErrNotFound) || missing.Slug != "" {
		t.Fatalf("missing project: %+v %v", missing, err)
	}

	_, err = repo.pool.Exec(ctx, `
		INSERT INTO projects (slug, name, summary, body, kind, visibility, sort_order, repo_url)
		VALUES ('secret-tool', 'Secret', 's', 'b', 'standard', 'private', 99, 'https://github.com/example/no')
	`)
	if err == nil {
		t.Fatal("private project accepted a repository URL")
	}
}

func TestRemoveWarehouseMigrationRoundTrip(t *testing.T) {
	repo := openSeeded(t)
	ctx := context.Background()
	m, err := migrate.New("file://"+migrationsDir(t), os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	defer func() {
		_, _ = m.Close()
	}()

	// 000004 sits above the warehouse removal. Roll back to the original seed.
	if err := m.Migrate(2); err != nil {
		t.Fatalf("down to version 2: %v", err)
	}
	projects, err := repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 5 || projects[3].Slug != "warehouse" || projects[4].SortOrder != 5 {
		t.Fatalf("down did not restore warehouse: %d projects", len(projects))
	}
	workflow, err := repo.Workflow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(workflow.Agents) != 7 || workflow.Agents[3].Slug != "warehouse" {
		t.Fatalf("down did not restore the warehouse agent: %+v", workflow.Agents)
	}

	if err := m.Up(); err != nil {
		t.Fatalf("up: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 4 {
		t.Fatalf("up left %d projects", len(projects))
	}
	assertPaperTrading(t, projects[1], paperTradingLibrary251)
	assertDealRadarRetired(t, projects[2])
}

func TestPaperTradingLibraryMigrationRoundTrip(t *testing.T) {
	repo := openSeeded(t)
	ctx := context.Background()
	m, err := migrate.New("file://"+migrationsDir(t), os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	defer func() {
		_, _ = m.Close()
	}()

	projects, err := repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertPaperTrading(t, projects[1], paperTradingLibrary251)

	bodies := map[string]string{"riksdagskollen": projects[0].Body, "halmstad-homes": projects[3].Body}
	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the agent team flow: %v", err)
	}
	assertAgentTeamFlow(t, repo, false)
	assertBuilderAndReviewer(t, repo, true)

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the Builder and Reviewer copy: %v", err)
	}
	assertBuilderAndReviewer(t, repo, false)

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the main project and retired DealRadar copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if projects[1].Slug != "dealradar" || projects[1].SortOrder != 2 || projects[1].Kind != domain.KindMain || projects[2].Slug != "paper-trading-bot" || projects[2].SortOrder != 3 {
		t.Fatalf("000020 down did not restore the project order: %+v", projects)
	}
	if projects[1].Summary != "AI-powered deal finder for Blocket.se. Listings are scraped, stored, scored, and notified on. The repository is private." || !strings.Contains(projects[1].Body, "A Go rewrite is in progress") || strings.Contains(projects[1].Body, "retired") {
		t.Fatalf("000020 down did not restore the DealRadar copy: %q / %s", projects[1].Summary, projects[1].Body)
	}
	if factValue(projects[1], "Status") != "" || factValue(projects[1], "Rewrite") != "Go, hexagonal, OpenAPI-first, event bus, React/TypeScript — in progress" || len(projects[1].Facts) != 3 {
		t.Fatalf("000020 down did not restore the DealRadar facts: %+v", projects[1].Facts)
	}
	profile, err := repo.Profile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if profile.Summary != "I build self-hosted web apps and the specialised AI assistants that work on them. Featured here: Riksdagsloggen, a paper-only trading lab, and private tools for deals and housing." {
		t.Fatalf("000020 down did not restore the 000012 profile summary: %s", profile.Summary)
	}
	workflow, err := repo.Workflow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertDemocracyTracker(t, workflow.Agents, "Riksdagskollen")

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the timelines and chamber copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(projects[0].Body, "/tidslinje/elskatt") || strings.Contains(projects[0].Body, "Okabe–Ito") || strings.Contains(projects[0].Body, "ME0002") || !strings.Contains(projects[0].Body, "/hetaste-fragorna") || !strings.Contains(projects[0].Body, "/elskatt") {
		t.Fatalf("000019 down did not restore the 000018 riksdagskollen body: %s", projects[0].Body)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the hottest questions copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(projects[0].Body, "/hetaste-fragorna") || strings.Contains(projects[0].Body, "/elskatt") || !strings.Contains(projects[0].Body, "votes sync hourly") {
		t.Fatalf("000018 down did not restore the 000017 riksdagskollen body: %s", projects[0].Body)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the hourly sync copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(projects[0].Body, "sync hourly") || !strings.Contains(projects[0].Body, "Ingestion runs daily, with automated freshness alerting.") || !strings.Contains(projects[0].Body, "what members said on X") {
		t.Fatalf("000017 down did not restore the 000016 riksdagskollen body: %s", projects[0].Body)
	}
	if got := factValue(projects[0], "Ingestion"); got != ingestionDaily {
		t.Fatalf("000017 down did not restore the ingestion fact: %q", got)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the X statements copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(projects[0].Body, "what members said on X") || !strings.Contains(projects[0].Body, "/euron") {
		t.Fatalf("000016 down did not restore the 000015 riksdagskollen body: %s", projects[0].Body)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the Euron copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(projects[0].Body, "/euron") || !strings.Contains(projects[0].Body, "/samhallsproblem") {
		t.Fatalf("000015 down did not restore the 000014 riksdagskollen body: %s", projects[0].Body)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the Samhällsproblem copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(projects[0].Body, "/samhallsproblem") || !strings.Contains(projects[0].Body, "/rambeslutet") {
		t.Fatalf("000014 down did not restore the 000013 riksdagskollen body: %s", projects[0].Body)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the budget framework copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(projects[0].Body, "/rambeslutet") || !strings.Contains(projects[0].Body, "Upcoming decisions") || !strings.Contains(projects[0].Body, "For schools") {
		t.Fatalf("000013 down did not restore the 000011 riksdagskollen body: %s", projects[0].Body)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the Riksdagsloggen profile summary: %v", err)
	}
	profile, err = repo.Profile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(profile.Summary, "Featured here: Riksdagskollen,") {
		t.Fatalf("000012 down did not restore the 000003 profile summary: %s", profile.Summary)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if projects[0].Name != "Riksdagsloggen" {
		t.Fatalf("000012 down changed the project name: %q", projects[0].Name)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the upcoming decisions copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(projects[0].Body, "Upcoming decisions") || !strings.Contains(projects[0].Body, "topic index") {
		t.Fatalf("000011 down did not restore the 000010 riksdagskollen body: %s", projects[0].Body)
	}
	if projects[0].Name != "Riksdagskollen" || projects[0].LiveURL == nil || *projects[0].LiveURL != "https://sdt.runevibe.se" {
		t.Fatalf("000011 down did not restore name/live URL: %q / %v", projects[0].Name, projects[0].LiveURL)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the topic index copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(projects[0].Body, "topic index") || !strings.Contains(projects[0].Body, "party-line rebels") {
		t.Fatalf("000010 down did not restore the 000009 riksdagskollen body: %s", projects[0].Body)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the party-line rebels copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(projects[0].Body, "party-line rebels") || !strings.Contains(projects[0].Body, "vote agreement matrix") {
		t.Fatalf("000009 down did not restore the 000008 riksdagskollen body: %s", projects[0].Body)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the vote agreement copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(projects[0].Body, "vote agreement matrix") || !strings.Contains(projects[0].Body, "party comparison") {
		t.Fatalf("000008 down did not restore the 000007 riksdagskollen body: %s", projects[0].Body)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down from the party comparison copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(projects[0].Body, "party comparison") || !strings.Contains(projects[0].Body, "party scorecards, a decisions feed") {
		t.Fatalf("000007 down did not restore the riksdagskollen body: %s", projects[0].Body)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 4 || projects[2].Slug != "paper-trading-bot" || projects[2].SortOrder != 3 {
		t.Fatalf("down changed project order: %+v", projects)
	}
	assertPaperTrading(t, projects[2], paperTradingBatch2)
	if _, err := repo.ProjectBySlug(ctx, "warehouse"); !errors.Is(err, ports.ErrNotFound) {
		t.Fatalf("paper-trading down restored warehouse: %v", err)
	}

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down to the 15-strategy copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertPaperTrading(t, projects[2], paperTradingLibrary)

	if err := m.Steps(-1); err != nil {
		t.Fatalf("down to the mint copy: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertPaperTrading(t, projects[2], paperTradingMint)

	if err := m.Steps(19); err != nil {
		t.Fatalf("up: %v", err)
	}
	projects, err = repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertPaperTrading(t, projects[1], paperTradingLibrary251)
	assertDealRadarRetired(t, projects[2])
	assertAgentTeamFlow(t, repo, true)
	if projects[0].Body != bodies["riksdagskollen"] || projects[3].Body != bodies["halmstad-homes"] {
		t.Fatal("down and up changed a project body")
	}
	if projects[0].Facts[0].Value != "3,957,311 as of 2026-10-24 (about 4 million)" {
		t.Fatalf("riksdag fact changed: %+v", projects[0].Facts)
	}
	profile, err = repo.Profile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if profile.Summary != mainProjectSummary {
		t.Fatalf("up did not restore the main project profile summary: %s", profile.Summary)
	}
	workflow, err = repo.Workflow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertDemocracyTracker(t, workflow.Agents, "Riksdagsloggen")
	if !strings.Contains(projects[0].Body, "/rambeslutet") {
		t.Fatalf("up did not restore the budget framework copy: %s", projects[0].Body)
	}
	if !strings.Contains(projects[0].Body, "/samhallsproblem") {
		t.Fatalf("up did not restore the Samhällsproblem copy: %s", projects[0].Body)
	}
	if !strings.Contains(projects[0].Body, "/euron") {
		t.Fatalf("up did not restore the Euron copy: %s", projects[0].Body)
	}
	if !strings.Contains(projects[0].Body, "what members said on X") {
		t.Fatalf("up did not restore the X statements copy: %s", projects[0].Body)
	}
	if !strings.Contains(projects[0].Body, "votes sync hourly") || factValue(projects[0], "Ingestion") != ingestionHourly {
		t.Fatalf("up did not restore the hourly sync copy: %s", projects[0].Body)
	}
	for _, phrase := range []string{"/hetaste-fragorna", "/regeringen/forlorade-voteringar", "/elskatt", "/uppdrag", "/data", "Precomputed party tallies"} {
		if !strings.Contains(projects[0].Body, phrase) {
			t.Fatalf("up did not restore %q: %s", phrase, projects[0].Body)
		}
	}
	for _, phrase := range []string{"/tidslinje/elskatt", "1993 to 2027", "Skatteverket", "Nord Pool", "ME0002", "/utskottsinitiativ", "Okabe–Ito", "/hetaste-fragorna/<slug>", "never calls Riksdagen live", "holds no AI API key"} {
		if !strings.Contains(projects[0].Body, phrase) {
			t.Fatalf("up did not restore %q: %s", phrase, projects[0].Body)
		}
	}
}

const (
	ingestionDaily  = "Daily, with automated freshness alerting"
	ingestionHourly = "Hourly for decisions, committee reports (betänkanden), and votes; daily for the rest, with automated freshness alerting"
)

const mainProjectSummary = "I build self-hosted web apps and the specialised AI assistants that work on them. My main project is Riksdagsloggen, a civic transparency site for the Swedish parliament. Also featured: a paper-only trading lab, a private homes map, and a retired private deal finder."

func assertDealRadarRetired(t *testing.T, project domain.Project) {
	t.Helper()
	if project.Slug != "dealradar" || project.SortOrder != 3 || project.Kind != domain.KindStandard {
		t.Fatalf("dealradar slot: %s sort=%d kind=%s", project.Slug, project.SortOrder, project.Kind)
	}
	if !strings.HasPrefix(project.Summary, "A retired AI-powered deal finder") || !strings.Contains(project.Summary, "were scraped") {
		t.Fatalf("dealradar summary is not past tense: %s", project.Summary)
	}
	if !strings.HasPrefix(project.Body, "DealRadar was an AI-powered deal finder") || !strings.Contains(project.Body, "DealRadar is retired.") {
		t.Fatalf("dealradar body is not past tense: %s", project.Body)
	}
	if got := factValue(project, "Status"); got != "Retired" {
		t.Fatalf("dealradar status fact = %q", got)
	}
	if got := factValue(project, "Rewrite"); got != "Go, hexagonal, OpenAPI-first, event bus, React/TypeScript" {
		t.Fatalf("dealradar rewrite fact = %q", got)
	}
	for _, text := range []string{project.Summary, project.Body, factValue(project, "Rewrite")} {
		if strings.Contains(text, "in progress") {
			t.Fatalf("dealradar still says in progress: %s", text)
		}
	}
}

func assertDemocracyTracker(t *testing.T, agents []domain.Agent, name string) {
	t.Helper()
	for _, agent := range agents {
		if agent.Slug == "democracy-tracker" {
			if agent.Owns != name || agent.Summary != "Owns "+name+"." {
				t.Fatalf("democracy tracker: %+v", agent)
			}
			return
		}
	}
	t.Fatal("democracy tracker agent missing")
}

// assertAgentTeamFlow checks the 000022 copy: present after up, replaced by the old steps after down.
func assertAgentTeamFlow(t *testing.T, repo *Repository, want bool) {
	t.Helper()
	workflow, err := repo.Workflow(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	text := workflow.Summary
	for i, step := range workflow.Steps {
		if step.SortOrder != i+1 {
			t.Fatalf("step %d: %+v", i, step)
		}
		names = append(names, step.Name)
		text += " " + step.Summary
	}
	for _, agent := range workflow.Agents {
		text += " " + agent.Summary
	}
	wantNames := "grill-me, to-spec, to-tickets, implement/tdd, code-review, pr"
	if want {
		wantNames = "Product Owner, GitHub issue, Builder, Reviewer, Argo CD"
	}
	if got := strings.Join(names, ", "); got != wantNames {
		t.Fatalf("steps = %s, want %s", got, wantNames)
	}
	for _, phrase := range []string{
		"P0, P1, P2, then ready-for-agent",
		"read-only review",
		"only when CI is green",
		"at most 2 fix rounds",
		"Grok Build",
		"Event-driven: every step is woken by a GitHub event or a finished job. Nothing polls.",
	} {
		if strings.Contains(text, phrase) != want {
			t.Fatalf("contains %q = %t, want %t: %s", phrase, !want, want, text)
		}
	}
	// Public copy never says where the agents run.
	if strings.Contains(text, "workstation") == want {
		t.Fatalf("workflow names the workstation = %t: %s", want, text)
	}
}

// assertBuilderAndReviewer checks the 000021 copy: present after up, gone after down.
func assertBuilderAndReviewer(t *testing.T, repo *Repository, want bool) {
	t.Helper()
	ctx := context.Background()
	workflow, err := repo.Workflow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	projects, err := repo.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	notes, err := repo.Infra(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var agents, infra string
	for _, agent := range workflow.Agents {
		agents += agent.Name + " "
	}
	for _, note := range notes {
		infra += note.Summary + " "
	}
	flow := workflow.Summary + " " + workflow.Steps[5].Summary
	for _, check := range []struct{ text, phrase string }{
		{agents, "Builder Reviewer"},
		{workflow.Summary, "dev-workflow and ponytail"},
		{workflow.Summary, "merges them"},
		{workflow.Steps[5].Summary, "Claude Code"},
		{projects[0].Body, "/nya-lagar"},
		{projects[0].Body, "Riksdagsåret 2026 i siffror"},
		{projects[3].Body, "final sale prices"},
		{projects[3].Body, "price-change view"},
		{projects[3].Body, "sold comparables"},
		{infra, "Traefik is the ingress controller"},
	} {
		if strings.Contains(check.text, check.phrase) != want {
			t.Fatalf("contains %q = %t, want %t: %s", check.phrase, !want, want, check.text)
		}
	}
	if strings.Contains(flow, "Cursor cloud agents") == want {
		t.Fatalf("workflow names Cursor cloud agents = %t: %s", want, flow)
	}
}

func factValue(project domain.Project, label string) string {
	for _, fact := range project.Facts {
		if fact.Label == label {
			return fact.Value
		}
	}
	return ""
}

type paperTradingCopy struct {
	summary string
	bodyHas []string
	bodyNot []string
	facts   []domain.Fact
}

func assertPaperTrading(t *testing.T, project domain.Project, want paperTradingCopy) {
	t.Helper()
	if project.Slug != "paper-trading-bot" {
		t.Fatalf("slug = %s", project.Slug)
	}
	if project.Summary != want.summary {
		t.Fatalf("summary = %q", project.Summary)
	}
	for _, phrase := range want.bodyHas {
		if !strings.Contains(project.Body, phrase) {
			t.Fatalf("body missing %q:\n%s", phrase, project.Body)
		}
	}
	for _, phrase := range want.bodyNot {
		if strings.Contains(project.Body, phrase) {
			t.Fatalf("body still contains %q:\n%s", phrase, project.Body)
		}
	}
	if len(project.Facts) != len(want.facts) {
		t.Fatalf("facts = %+v", project.Facts)
	}
	for i, fact := range want.facts {
		if project.Facts[i] != fact {
			t.Fatalf("fact %d = %+v, want %+v", i, project.Facts[i], fact)
		}
	}
}

var paperTradingLibrary251 = paperTradingCopy{
	summary: "Paper-only BTC research that scores a library of 251 published strategies and automatically seats each library pass that stays positive after fees out of sample and on a sealed holdout. 44 of 251 pass, and 46 champions trade on paper. No real money.",
	bodyHas: []string{
		"does not handle real money",
		"isolated paper account that starts at 10,000",
		"library of 251 published, cited strategies",
		"2017-08-17",
		"v7b, dated 2026-10-29",
		"2018-12-01 to 2025-09-30",
		"2025-10-01 to 2026-10-01",
		"a canonical library pass is seated automatically",
		"A 5-minute pass stays proposed",
		"all 251 library strategies have been tested and 44 pass",
		"All 44 library passes are seated as paper forward-test champions",
		"35,667 unique strategy candidates",
		"all 127 earlier champions were retested and retired",
		"dip_234b and dip_240b, were admitted afterwards on 2026-10-09",
		"so 46 champions run in total",
	},
	bodyNot: []string{
		"ETH",
		"Mint is a deterministic generator",
		"18,867",
		"Sharpe ratio of at least 0.30",
		"library of 32 published",
		"library of 15 published",
		"A second batch of 17",
		"3 of the 15",
		"None of the three beat plain buy-and-hold",
		"a pass is never seated on its own",
		"all 32 library strategies have been tested and 7 pass",
		"so nine champions run in total",
		"manual approval",
		"A pass is only proposed",
	},
	facts: []domain.Fact{
		{Label: "Discovery", Value: "Library of 251 cited strategies on daily BTC"},
		{Label: "Passed", Value: "44 of 251 as of 2026-11-14"},
		{Label: "Champions", Value: "46 (44 library passes, plus dip_234b and dip_240b)"},
		{Label: "Gate", Value: "Positive net P&L after a 0.1% fee + 2 bps, out of sample from 2018-12-01 to 2025-09-30 and on a sealed holdout from 2025-10-01 to 2026-10-01, both still positive at 2x fees + 5 bps; at least 8 out-of-sample round trips and 2 holdout trades"},
		{Label: "Earlier search", Value: "35,667 candidates tested before the library switch"},
		{Label: "Markets", Value: "Paper-only BTC. No real money."},
	},
}

var paperTradingBatch2 = paperTradingCopy{
	summary: "Paper-only BTC research that scores a library of 32 published strategies and only proposes ones that stay positive after fees out of sample and on a sealed holdout. Six library passes are seated as paper forward tests after a manual approval. No real money.",
	bodyHas: []string{
		"does not handle real money",
		"isolated paper account that starts at 10,000",
		"library of 32 published, cited strategies",
		"A second batch of 17 was added to the original 15.",
		"2017-08-17",
		"v7b, dated 2026-10-29",
		"2018-12-01 to 2025-09-30",
		"2025-10-01 to 2026-10-01",
		"a pass is never seated on its own",
		"all 32 library strategies have been tested and 7 pass",
		"lib.rsi2 (RSI(2)), lib.sma200 (SMA 200), lib.ichimoku (Ichimoku), lib.rsi14 (RSI(14)), lib.tsmom180d (180-day time-series momentum), and lib.rsi2_10 (RSI(2) below 10)",
		"lib.sma100 (SMA 100) is the other pass, and it stays an unproven forward test",
		"35,667 unique strategy candidates",
		"all 127 earlier champions were retested and retired",
		"dip_234b and dip_240b, were admitted afterwards on 2026-10-09",
		"so nine champions run in total",
	},
	bodyNot: []string{
		"ETH",
		"Mint is a deterministic generator",
		"18,867",
		"Sharpe ratio of at least 0.30",
		"library of 15 published",
		"3 of the 15",
		"None of the three beat plain buy-and-hold",
	},
	facts: []domain.Fact{
		{Label: "Discovery", Value: "Library of 32 cited strategies on daily BTC"},
		{Label: "Passed", Value: "7 of 32 as of 2026-10-30"},
		{Label: "Gate", Value: "Positive net P&L after a 0.1% fee + 2 bps, out of sample from 2018-12-01 to 2025-09-30 and on a sealed holdout from 2025-10-01 to 2026-10-01, both still positive at 2x fees + 5 bps; at least 8 out-of-sample round trips and 2 holdout trades"},
		{Label: "Earlier search", Value: "35,667 candidates tested before the library switch"},
		{Label: "Markets", Value: "Paper-only BTC. No real money."},
	},
}

var paperTradingLibrary = paperTradingCopy{
	summary: "Paper-only BTC research that scores a library of published strategies and only proposes ones that stay positive after fees out of sample and on a sealed holdout. No real money.",
	bodyHas: []string{
		"does not handle real money",
		"isolated paper account that starts at 10,000",
		"library of 15 published, cited strategies",
		"2017-08-17",
		"v7b, dated 2026-10-29",
		"2018-12-01 to 2025-09-30",
		"2025-10-01 to 2026-10-01",
		"lib.rsi2, lib.sma100, and lib.sma200",
		"None of the three beat plain buy-and-hold",
		"35,667 unique strategy candidates",
		"all 127 earlier champions were retested and retired",
	},
	bodyNot: []string{
		"ETH",
		"Mint is a deterministic generator",
		"18,867",
		"Sharpe ratio of at least 0.30",
	},
	facts: []domain.Fact{
		{Label: "Discovery", Value: "Library of 15 cited strategies on daily BTC"},
		{Label: "Passed", Value: "3 of 15 as of 2026-10-29"},
		{Label: "Gate", Value: "Positive net P&L after a 0.1% fee + 2 bps, out of sample from 2018-12-01 to 2025-09-30 and on a sealed holdout from 2025-10-01 to 2026-10-01, both still positive at 2x fees + 5 bps; at least 8 out-of-sample round trips and 2 holdout trades"},
		{Label: "Earlier search", Value: "35,667 candidates tested before the library switch"},
		{Label: "Markets", Value: "Paper-only BTC. No real money."},
	},
}

var paperTradingMint = paperTradingCopy{
	summary: "Paper-only BTC and ETH research. Strategies are generated, backtested, and kept only when they clear a frozen walk-forward gate. No real money.",
	bodyHas: []string{
		"The paper trading bot searches for BTC and ETH strategies on paper. It does not place real orders and it does not handle real money.",
		"Mint is a deterministic generator. It builds AND-combinations of indicator conditions, at most seven conditions each, and it only adds a new family of conditions from peer-reviewed research. Farm is a set of stateless workers that lease candidates and backtest them.",
		"A frozen walk-forward gate decides what may be called a pass: 23 out-of-sample windows covering about 5.7 years, at least 30 trades, a Sharpe ratio of at least 0.30, and a result that beats both a moving-average baseline and buy-and-hold.",
		"As of 2026-10-27, 18,867 strategies had been backtested and 122 had passed, about 0.6 percent. When the gate was tightened in early October 2026, all 127 earlier champions were retested and retired. The gate is preferred over a longer list of winners.",
		"The stack is Python (pandas, ccxt), a React dashboard, and k3s with Argo CD. Continuous integration builds the image and the deploy pins the commit. The project is built on virattt/ai-hedge-fund (MIT).",
	},
	facts: []domain.Fact{
		{Label: "Backtested", Value: "18,867 strategies as of 2026-10-27"},
		{Label: "Passed the gate", Value: "122 (about 0.6%)"},
		{Label: "Retired champions", Value: "127 retested and retired when the gate was tightened in early October 2026"},
		{Label: "Gate", Value: "23 out-of-sample windows over about 5.7 years; at least 30 trades; Sharpe at least 0.30; must beat a moving-average baseline and buy-and-hold"},
		{Label: "Markets", Value: "Paper-only BTC and ETH. No real money."},
	},
}

func openSeeded(t *testing.T) *Repository {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		if os.Getenv("REQUIRE_DB") == "1" {
			t.Fatal("DATABASE_URL is required")
		}
		t.Skip("DATABASE_URL not set")
	}

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	// This helper drops the public schema, so it must never reach a remote database.
	if host := cfg.ConnConfig.Host; host != "localhost" && host != "127.0.0.1" {
		t.Fatalf("DATABASE_URL host must be localhost or 127.0.0.1, got %q", host)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `DROP SCHEMA IF EXISTS public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatal(err)
	}

	m, err := migrate.New("file://"+migrationsDir(t), url)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	defer func() {
		_, _ = m.Close()
	}()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("migrate up: %v", err)
	}
	return NewRepository(pool)
}

func migrationsDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "migrations")
}

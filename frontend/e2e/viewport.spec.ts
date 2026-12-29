import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";

const projects = [
  { slug: "riksdagskollen", name: "Riksdagsloggen", kind: "flagship" },
  { slug: "dealradar", name: "DealRadar", kind: "main" },
  { slug: "paper-trading-bot", name: "Paper Trading Bot", kind: "standard" },
  { slug: "halmstad-homes", name: "Halmstad homes map", kind: "smaller" },
].map(
  ({ slug, name, kind }, index) => ({
    slug,
    name,
    summary: "Summary",
    body: "Body",
    kind,
    visibility: "public",
    sortOrder: index + 1,
    liveUrl: index === 1 ? null : `https://${index}.example.test`,
    repoUrl: null,
    credit: null,
    facts: [{ label: "Individual member votes", value: "3,957,311 as of 2026-10-24 (about 4 million)" }],
  }),
);

const agents = ["Chief of Staff", "Paper Trader", "Democracy Tracker", "Apartment Finder", "Parking watcher", "Portfolio", "Builder", "Reviewer"].map(
  (name, index) => ({
    slug: index === 0 ? "chief-of-staff" : name.toLowerCase().replace(/\s+/g, "-"),
    name,
    owns: index === 0 ? "The fleet" : name,
    summary: index === 0 ? "Coordinates the other agents." : `Owns ${name}.`,
    sortOrder: index + 1,
  }),
);

const steps = [
  {
    slug: "product-owner",
    name: "Product Owner",
    summary:
      "One per project. Watches the news and the project, and takes requests from Alexander in chat. Files GitHub issues from a fixed template: Goal, Scope, Done-when, Verification. Never writes code.",
  },
  {
    slug: "github-issue",
    name: "GitHub issue",
    summary:
      "Carries a priority label: P0, P1, P2, or ready-for-agent. The label is the trigger.",
  },
  {
    slug: "builder",
    name: "Builder",
    summary:
      "Woken by a new labelled issue or a merge. Picks the next issue by priority: P0, P1, P2, then ready-for-agent. Uses Claude Code for UI and Grok Build for backend and CI. A redesign starts with a mockup and waits for Alexander's OK. Opens the pull request as Alexander and never merges it.",
  },
  {
    slug: "reviewer",
    name: "Reviewer",
    summary:
      "Independent and woken by a new pull request. Runs a read-only review. Squash-merges only when CI is green and nothing blocks. Otherwise the findings go back to Builder, for at most 2 fix rounds. Product and redesign decisions wait for Alexander.",
  },
  {
    slug: "argo-cd",
    name: "Argo CD",
    summary:
      "Deploys main to k3s.",
  },
].map((step, index) => ({ ...step, sortOrder: index + 1 }));

test.beforeEach(async ({ page }) => {
  await page.route("**/api/v1/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    const payloads: Record<string, unknown> = {
      "/api/v1/profile": {
        name: "Alexander Runemark",
        headline: "Go + TypeScript engineer shipping self-hosted apps with AI agents",
        summary: "Self-hosted apps and the assistants that work on them.",
        githubUrl: "https://github.com/Runemark7",
        linkedinUrl: null,
      },
      "/api/v1/projects": { projects },
      "/api/v1/skills": {
        usedOftenMinProjects: 2,
        skills: [
          {
            slug: "go",
            name: "Go",
            summary: "Backend language.",
            category: "language",
            basis: "projects",
            sortOrder: 1,
            projectCount: 3,
            usedOften: true,
            usages: projects.slice(0, 3).map((project) => ({
              projectSlug: project.slug,
              projectName: project.name,
            })),
          },
          {
            slug: "typescript-react",
            name: "TypeScript/React",
            summary: "TypeScript user interfaces, including React apps.",
            category: "frontend",
            basis: "projects",
            sortOrder: 2,
            projectCount: 5,
            usedOften: true,
            usages: projects.map((project) => ({ projectSlug: project.slug, projectName: project.name })),
          },
          {
            slug: "arch",
            name: "Arch Linux",
            summary: "Daily desktop.",
            category: "desktop",
            basis: "daily_driver",
            sortOrder: 2,
            projectCount: 0,
            usedOften: false,
            usages: [],
          },
        ],
      },
      "/api/v1/workflow": {
        summary: "Each pull request gets a code review before merge.",
        agents,
        steps,
      },
      "/api/v1/infra": {
        notes: [{ slug: "k3s", title: "k3s", summary: "Single-node k3s on Hetzner.", sortOrder: 1 }],
      },
    };
    const body = payloads[path];
    if (!body) {
      await route.fulfill({ status: 404, contentType: "application/json", body: '{"error":"not found"}' });
      return;
    }
    await route.fulfill({ contentType: "application/json", body: JSON.stringify(body) });
  });

  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1, name: "Alexander Runemark" })).toBeVisible();
});

for (const width of [375, 390]) {
  test(`document width matches the viewport at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 844 });
    await expect(page.getByText("Daily driver")).toBeVisible();
    await expect(page.getByRole("link", { name: /See the work/ })).toBeVisible();
    await expect(page.getByText("TODO")).toHaveCount(0);
    await expect(page.getByRole("link", { name: /LinkedIn/ })).toHaveCount(0);

    const metrics = await page.evaluate(() => ({
      innerWidth: window.innerWidth,
      scrollWidth: document.documentElement.scrollWidth,
      clientWidth: document.documentElement.clientWidth,
    }));
    // scrollbar-gutter: stable can make scrollWidth a few pixels under clientWidth.
    // The failure is content wider than the viewport.
    expect(metrics.innerWidth).toBe(width);
    expect(metrics.scrollWidth).toBeLessThanOrEqual(metrics.clientWidth);
    expect(metrics.scrollWidth).toBeLessThanOrEqual(metrics.innerWidth);
  });
}

test("agent workflow is a legible vertical list at 375px", async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 844 });
  const items = page.getByRole("list", { name: "Agent workflow" }).getByRole("listitem");
  await expect(items.getByRole("heading")).toHaveText(steps.map((step) => step.name));

  const boxes = await items.evaluateAll((nodes) =>
    nodes.map((node) => {
      const { left, right, top, bottom } = node.getBoundingClientRect();
      const fontSizes = [...node.querySelectorAll("span:not([aria-hidden]), h4, p")].map((el) =>
        parseFloat(getComputedStyle(el).fontSize),
      );
      return { left, right, top, bottom, minFont: Math.min(...fontSizes) };
    }),
  );
  boxes.forEach((box, index) => {
    expect(box.left).toBe(boxes[0].left);
    expect(box.right).toBeLessThanOrEqual(375);
    expect(box.minFont).toBeGreaterThanOrEqual(13);
    if (index > 0) expect(box.top).toBeGreaterThanOrEqual(boxes[index - 1].bottom);
  });
});

test("home page has no WCAG 2.2 AA violations", async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 844 });
  const { violations } = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"])
    .analyze();
  expect(violations).toEqual([]);
});

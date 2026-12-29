-- Replace the skills-based coding steps with the agent team flow, and match the Builder and Reviewer fleet copy to it.
DELETE FROM workflow_steps;

INSERT INTO workflow_steps (slug, name, summary, sort_order) VALUES
    ('product-owner', 'Product Owner', 'One per project. Watches the news and the project, and takes requests from Alexander in chat. Files GitHub issues from a fixed template: Goal, Scope, Done-when, Verification. Never writes code.', 1),
    ('github-issue', 'GitHub issue', 'Carries a priority label: P0, P1, P2, or ready-for-agent. The label is the trigger.', 2),
    ('builder', 'Builder', 'Woken by a new labelled issue or a merge. Picks the next issue by priority: P0, P1, P2, then ready-for-agent. Uses Claude Code for UI and Grok Build for backend and CI. A redesign starts with a mockup and waits for Alexander''s OK. Opens the pull request as Alexander and never merges it.', 3),
    ('reviewer', 'Reviewer', 'Independent and woken by a new pull request. Runs a read-only review. Squash-merges only when CI is green and nothing blocks. Otherwise the findings go back to Builder, for at most 2 fix rounds. Product and redesign decisions wait for Alexander.', 4),
    ('argo-cd', 'Argo CD', 'Deploys main to k3s.', 5);

UPDATE site_copy
SET value = 'A fleet of specialised assistants, each owning one project or one job, coordinate with each other. Product Owners file issues, one Builder builds them, an independent Reviewer merges, and Argo CD deploys. Event-driven: every step is woken by a GitHub event or a finished job. Nothing polls.'
WHERE key = 'workflow_summary';

UPDATE agents
SET summary = 'Builds the next labelled issue with Claude Code or Grok Build and opens the pull request.'
WHERE slug = 'builder';

UPDATE agents
SET summary = 'Runs an independent, read-only review of each pull request and merges it when CI is green and nothing blocks.'
WHERE slug = 'reviewer';

-- Restore the 000002 steps and the 000021 pull request, summary, Builder, and Reviewer copy.
DELETE FROM workflow_steps;

INSERT INTO workflow_steps (slug, name, summary, sort_order) VALUES
    ('grill-me', 'grill-me', 'Question the idea until the language is sharp.', 1),
    ('to-spec', 'to-spec', 'Write the specification from that language.', 2),
    ('to-tickets', 'to-tickets', 'Break the specification into tickets.', 3),
    ('implement-tdd', 'implement/tdd', 'Implement the tickets with tests.', 4),
    ('code-review', 'code-review', 'Review the resulting change.', 5),
    ('pr', 'pr', 'Builder opens the pull request through Claude Code. Reviewer, an independent agent, does the code review and merges it.', 6);

UPDATE site_copy
SET value = 'A fleet of specialised assistants, each owning one project or one job, coordinate with each other. The coding workflow follows Matt Pocock''s skills, in this order. The dev-workflow and ponytail skills govern planning and implementation. Builder opens the pull requests through Claude Code. Reviewer, an independent agent, does the code review and merges them.'
WHERE key = 'workflow_summary';

UPDATE agents
SET summary = 'Hands each coding job to Claude Code on Alexander''s own workstation and opens the pull request.'
WHERE slug = 'builder';

UPDATE agents
SET summary = 'Reviews each pull request independently and merges it.'
WHERE slug = 'reviewer';

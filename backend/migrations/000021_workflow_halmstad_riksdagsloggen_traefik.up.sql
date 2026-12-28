-- Builder and Reviewer join the fleet and own the pull request step. Adds the Halmstad sold-homes copy, new Riksdagsloggen pages, and the Traefik note.
INSERT INTO agents (slug, name, owns, summary, sort_order) VALUES
    ('builder', 'Builder', 'Coding jobs', 'Hands each coding job to Claude Code on Alexander''s own workstation and opens the pull request.', 7),
    ('reviewer', 'Reviewer', 'PR review and merge', 'Reviews each pull request independently and merges it.', 8);

UPDATE workflow_steps
SET summary = 'Builder opens the pull request through Claude Code. Reviewer, an independent agent, does the code review and merges it.'
WHERE slug = 'pr';

UPDATE site_copy
SET value = 'A fleet of specialised assistants, each owning one project or one job, coordinate with each other. The coding workflow follows Matt Pocock''s skills, in this order. The dev-workflow and ponytail skills govern planning and implementation. Builder opens the pull requests through Claude Code. Reviewer, an independent agent, does the code review and merges them.'
WHERE key = 'workflow_summary';

UPDATE projects
SET body = replace(body, 'The repository is private.', $body$Sold homes have a statistics view and a map with final sale prices. A price-change view shows which homes were lowered, raised, or left unchanged, and each listing keeps its history as a timeline. Listings open on a full-page detail view with sold comparables from the same area. The map names the listing sources it scans, with a live pin count for each.

The repository is private.$body$)
WHERE slug = 'halmstad-homes';

UPDATE projects
SET body = replace(body, ' A data page at /data puts', $body$ Each new law has its own shareable page with an og:image card under /nya-lagar, and a year-in-numbers page, Riksdagsåret 2026 i siffror, has share cards for its figures. Speech (anförande) pages use an editorial layout that shows where the speech sits in the debate, and budget data, structured data, and llms.txt are served to crawlers. A data page at /data puts$body$)
WHERE slug = 'riksdagskollen';

INSERT INTO infra_notes (slug, title, summary, sort_order) VALUES
    ('traefik', 'Traefik', 'Traefik is the ingress controller. All apps switched from ingress-nginx on 2026-12-28.', 7);

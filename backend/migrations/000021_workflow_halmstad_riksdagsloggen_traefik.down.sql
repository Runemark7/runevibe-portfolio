-- Restore the 000002 workflow and Halmstad copy and the 000019 Riksdagsloggen body.
DELETE FROM infra_notes WHERE slug = 'traefik';

UPDATE projects
SET body = replace(body, $body$ Each new law has its own shareable page with an og:image card under /nya-lagar, and a year-in-numbers page, Riksdagsåret 2026 i siffror, has share cards for its figures. Speech (anförande) pages use an editorial layout that shows where the speech sits in the debate, and budget data, structured data, and llms.txt are served to crawlers.$body$, '')
WHERE slug = 'riksdagskollen';

UPDATE projects
SET body = replace(body, $body$Sold homes have a statistics view and a map with final sale prices. A price-change view shows which homes were lowered, raised, or left unchanged, and each listing keeps its history as a timeline. Listings open on a full-page detail view with sold comparables from the same area. The map names the listing sources it scans, with a live pin count for each.

$body$, '')
WHERE slug = 'halmstad-homes';

UPDATE site_copy
SET value = 'A fleet of specialised assistants, each owning one project or one job, coordinate with each other. The coding workflow follows Matt Pocock''s skills, in this order. Cursor cloud agents open the pull requests. Each pull request gets a code review, by Alexander or a review agent, before merge.'
WHERE key = 'workflow_summary';

UPDATE workflow_steps
SET summary = 'Cursor cloud agents open the pull request. A code review, by Alexander or a review agent, happens before merge.'
WHERE slug = 'pr';

DELETE FROM agents WHERE slug IN ('builder', 'reviewer');

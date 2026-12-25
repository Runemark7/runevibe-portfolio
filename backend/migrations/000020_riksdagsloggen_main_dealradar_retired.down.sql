-- Restore the 000012 profile summary, the 000002 agent row, and the 000002 DealRadar copy and order.
UPDATE profile SET summary = 'I build self-hosted web apps and the specialised AI assistants that work on them. Featured here: Riksdagsloggen, a paper-only trading lab, and private tools for deals and housing.';

UPDATE agents SET owns = 'Riksdagskollen', summary = 'Owns Riksdagskollen.' WHERE slug = 'democracy-tracker';

DELETE FROM project_facts WHERE project_slug = 'dealradar' AND label = 'Status';

UPDATE project_facts
SET value = 'Go, hexagonal, OpenAPI-first, event bus, React/TypeScript — in progress'
WHERE project_slug = 'dealradar' AND label = 'Rewrite';

UPDATE projects SET sort_order = 100 WHERE slug = 'dealradar';
UPDATE projects SET sort_order = 3 WHERE slug = 'paper-trading-bot';

UPDATE projects
SET sort_order = 2,
    kind = 'main',
    summary = 'AI-powered deal finder for Blocket.se. Listings are scraped, stored, scored, and notified on. The repository is private.',
    body = $body$DealRadar is an AI-powered deal finder for Blocket.se. It scrapes listings, tracks them in PostgreSQL, and asks a model to score each listing from 1 to 10. A notification goes out for the listings that score well. Tradera market prices are used as price context. People create deal requests and subscriptions.

The original application is Python and Flask, with n8n for the surrounding automation. A Go rewrite is in progress: hexagonal architecture, an OpenAPI contract, an event bus, and a React and TypeScript client.

The repository is private, and there is no public deployment to link.$body$
WHERE slug = 'dealradar';

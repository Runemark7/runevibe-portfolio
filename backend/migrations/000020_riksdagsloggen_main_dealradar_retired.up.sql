-- Riksdagsloggen is the main project. DealRadar is retired and moves below Paper Trading Bot.
-- sort_order is UNIQUE, so park DealRadar in a free slot first.
UPDATE projects SET sort_order = 100 WHERE slug = 'dealradar';
UPDATE projects SET sort_order = 2 WHERE slug = 'paper-trading-bot';

UPDATE projects
SET sort_order = 3,
    kind = 'standard',
    summary = 'A retired AI-powered deal finder for Blocket.se. Listings were scraped, stored, scored, and notified on. The repository is private.',
    body = $body$DealRadar was an AI-powered deal finder for Blocket.se. It scraped listings, tracked them in PostgreSQL, and asked a model to score each listing from 1 to 10. A notification went out for the listings that scored well. Tradera market prices were used as price context. People created deal requests and subscriptions.

The original application was Python and Flask, with n8n for the surrounding automation. A Go rewrite used hexagonal architecture, an OpenAPI contract, an event bus, and a React and TypeScript client.

DealRadar is retired. The repository is private, and there is no public deployment to link.$body$
WHERE slug = 'dealradar';

UPDATE project_facts
SET value = 'Go, hexagonal, OpenAPI-first, event bus, React/TypeScript'
WHERE project_slug = 'dealradar' AND label = 'Rewrite';

INSERT INTO project_facts (project_slug, sort_order, label, value) VALUES
    ('dealradar', 4, 'Status', 'Retired');

UPDATE agents SET owns = 'Riksdagsloggen', summary = 'Owns Riksdagsloggen.' WHERE slug = 'democracy-tracker';

UPDATE profile SET summary = 'I build self-hosted web apps and the specialised AI assistants that work on them. My main project is Riksdagsloggen, a civic transparency site for the Swedish parliament. Also featured: a paper-only trading lab, a private homes map, and a retired private deal finder.';

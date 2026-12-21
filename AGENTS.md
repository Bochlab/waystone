# Waystone contributor notes

Start with docs/PLAN.md, docs/PROGRESS.md and docs/DECISIONS.md. Keep them current as you work.
The server embeds web/dist. Run npm ci, npm test and npm run build in web before running go test ./... and go build -o waystone . at the root.
Use only a disposable database for WAYSTONE_TEST_DATABASE_URL. Never commit databases, credentials or local environment files. Keep browser tests local. Do not change live infrastructure or publish releases without permission.

Use the ctx7 CLI outside the sandbox for current library, SDK, framework, CLI and service documentation, even for familiar tools. Resolve first with npx ctx7@latest library "Official name" "specific question" unless given an explicit /org/project ID. Choose the most relevant high-quality match. Fetch npx ctx7@latest docs /org/project "one concept" (use the resolved version ID for version-specific work). At most three commands per question. Keep queries free of secrets. Retry network errors outside the sandbox. For quota errors inform the user and suggest npx ctx7@latest login or CONTEXT7_API_KEY. This does not apply to general programming or library-independent refactoring, review and debugging.

# Delivery plan

All five steps are complete for the public source and GitHub Pages site. [Verification notes](PROGRESS.md) cover the results, known limits and checks that need a real deployment. Binary releases and registry publication remain separate.

1. Review similar projects, establish a shared API and decide how to handle the working name.
2. Build the embedded server, SQLite and PostgreSQL schema, address-bar resolution, session management and first-run UI.
3. Exercise permissions, browser workflows, data transfer, optional MCP and OIDC. Inspect real screenshots at desktop and phone sizes.
4. Verify portable builds, Docker, Helm and installation examples. Write operator guides, attribution and release checks.
5. Review the integrated project, publish the source to Bochlab, deploy GitHub Pages through Actions and check CI. Keep infrastructure tests isolated and document remaining limits.

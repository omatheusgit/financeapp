# pkg/mcp

> AI tools over MCP. Skip unless the task is about AI access.
> Disabled by default in the deploy.
> Updated 2026-12-27 · ADR-0008, 0011

- Read-only, except adding a transaction in two steps (preview, then confirm). No tool edits or deletes.
- Do not turn MCP on in deploy files without a decision of the owner.
- Reach finance modules only through `finance.go`.

---
id: core
description: "Repository-wide engineering & security rules"
always_apply: true
priority: 10
---

- Run unit tests and linters before finishing changes.
- Keep pull requests small, focused, and free of unrelated formatting diffs.
- Never hardcode API keys, tokens, or `.env` secrets in source or test fixtures.

### Internal / Infra

- **The model generator reads the response types the API contract now publishes**, falling back to observed responses and `unobserved.json` where a type is `unknown` or absent; regenerating against the pinned contract changes no model. `docs/ARCHITECTURE.md` maps each contract type to Go.

### Internal / Infra

- **The model generator's pinned inputs carry only public provenance**: `unobserved.json` entries are now just the field's class or JSON type, the generator no longer requires a source location after it, and `contract.json` and `or-filters.json` name only the API source commit they came from; regeneration changes no model.

### Internal / Infra

- **Releases cut on labeled merge**: a merged PR labeled `version:patch`, `version:minor`, or `version:major` bumps `Version` and the README banner, graduates the changelog, tags, and publishes the GitHub Release with that version's notes; `skip version` keeps a PR out.
- **Changelog fragments**: a PR adds `changelog.d/<branch>.md` instead of editing `CHANGELOG.md`, and the changelog check enforces it. See `CONTRIBUTING.md`.
- **Docs dispatch holds no credential**: `docs-dispatch.yml` assumes an AWS role over GitHub OIDC and invokes the `sdk-docs-dispatch` Lambda instead of minting a GitHub App token.

## What

<!-- A short description of the change. -->

## Why

<!-- The motivation. Link the issue this closes (e.g. "Closes #42"). -->

## Testing

<!--
How did you verify this works? Examples:
- `make ci` passes locally
- New unit tests in foo_test.go cover the bug
- Hit the live API with `TANGO_API_KEY=... make integration`
-->

## Checklist

- [ ] `make ci` is green locally
- [ ] New exported identifiers have godoc
- [ ] Changelog fragment added as `changelog.d/<branch>.md`
- [ ] Labeled `version:patch`, `version:minor`, `version:major`, or `skip version`
- [ ] Docs and `README.md` updated if user-facing
- [ ] No new external runtime dependencies (or discussed in an issue)

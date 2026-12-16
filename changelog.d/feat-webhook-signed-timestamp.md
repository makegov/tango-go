### Breaking

- **The module path is now `github.com/makegov/tango-go/v3`**, as Go requires of a v2+ module; versions 1.x and 2.x were skipped to align the Go, Node, and Python SDKs at 3.0.0. Importers change `github.com/makegov/tango-go` (and `github.com/makegov/tango-go/webhooks`) to `github.com/makegov/tango-go/v3` (and `.../v3/webhooks`), then run `go get github.com/makegov/tango-go/v3`.
- **`webhooks.VerifyRequest` and `webhooks.Middleware` verify the timestamped `X-Tango-Webhook-Signature`** (Tango API 5.22.0), rejecting a `t` more than 300 seconds off, and check the deprecated `X-Tango-Signature` only with `webhooks.WithLegacyFallback()`. Existing calls compile unchanged (see `docs/WEBHOOKS.md#migrating-from-x-tango-signature`).
- **Verification failures are specific errors:** `ErrMissingSignature`, `ErrMalformedSignature`, `ErrTimestampOutOfTolerance`, and `ErrNoMatchingSignature`, each matching `ErrInvalidSignature` under `errors.Is`; a caller comparing with `== webhooks.ErrInvalidSignature` must switch to `errors.Is`.

### Added

- **`webhooks.VerifyTimestamped`** checks an `X-Tango-Webhook-Signature` value in constant time, accepting a match on any `v1`; `WithTolerance`, `WithClock`, and `WithAdditionalSecrets` (the old secret during a rotation) configure it and the receivers.
- **`webhooks.GenerateTimestamped`, `ParseTimestamped`, and `TimestampedDigest`**, plus the `TimestampedSignatureHeader`, `LegacySignatureHeader`, and `DefaultTolerance` constants. A zero or negative `WithTolerance` returns `ErrInvalidTolerance`, and `Middleware` panics on it.
- **`RotateWebhookEndpointSecret`** over `POST /api/webhooks/endpoints/{id}/rotate-secret/` issues a new signing secret, returned in `Secret`, and keeps the old one signing for `WebhookEndpointRotateSecretInput.OverlapHours` (0–168, server default 24).
- **`WebhookEndpoint.PreviousSecretExpiresAt`**, when a rotated-out secret stops signing, and **`WebhookSamplePayloadResponse.LegacySignatureHeader`**.

### Changed

- **`WebhookEndpoint.Secret` is nil on list, get, and update**: Tango API 5.22.0 returns the secret only from create and rotate.

### Deprecated

- **`webhooks.Generate`, `Verify`, `Parse`, and `SignatureHeader`**, which cover the body-only `X-Tango-Signature` header: it carries no timestamp, so a captured delivery verifies forever, and it is signed with the current secret only during a rotation. Tango stops sending the header in API v6.1.0 (January 2027).

# Loop9 production patches

This branch is based on upstream Evolution Go `0.7.2` and carries the minimal
Loop9 production safeguards that are not present in that release.

## Release

- Branch: `production/0.7.2-loop9`
- Version/image: `0.7.2-loop9.6`
- Previous production image: `0.7.2-loop9.5`

## Preserved safeguards

1. `always_online=false` sends unavailable presence and disables active delivery
   receipts without forcing `SetPassive(true)`.
2. Presence scheduling stops when the stored setting is disabled or the client
   disconnects. It does not compete with the client lifecycle kill channel.
3. WhatsApp Web's current version is applied to the global websocket handshake,
   base client payload and registration device properties.
4. An immediate connect recovers a stale runtime pointer.
5. A new pairing session clears any QR persisted by the previous websocket.
6. QR credentials are never printed to logs.
7. Omitting `webhookUrl` during reconnect preserves the current route. An
   explicit empty value still clears it.
8. Ordinary API operations restore only sessions marked connected in the
   database. A disconnected instance requires an explicit connect or pair, so a
   failed send or background group check cannot open QR pairing by itself.
9. Cache-cleanup logs never include instance tokens.
10. Group participant updates preserve the per-participant WhatsApp result
    instead of turning rejections into a generic success response.
11. The group-participant route validates the documented lowercase
    `participants` array with the array validator, instead of rejecting it as
    an empty scalar field.
12. WhatsApp sessions share one process-level SQL store and the bounded AUTH
    database pool. Reconnects no longer create orphan pools that retain idle
    PostgreSQL connections until the server reaches `max_connections`.
13. whatsmeow pinned to upstream `a238105` ("client: handle `<status>` nodes",
    same as evolution-go PR #220). The older pin never acked contacts' media
    Status stanzas, so WhatsApp stalled the offline queue and closed the stream
    with `<ack class="status" type="media"/>`; instances stayed `connected`
    while receiving nothing.

## QR cooldown fix

Upstream `0.7.2` stops the QR session after the configured rotation limit by
sending the runtime kill signal. The old lifecycle handler restarted every
killed client unconditionally. That produced a new batch of five QR codes,
timed out, and repeated forever.

Loop9 treats logout, stop and QR timeout as terminal. A later explicit connect
or pair request starts a fresh client. This prevents a WhatsApp-side device-link
cooldown from being continuously renewed.

## Validation

```bash
docker build --target build --build-arg VERSION=0.7.2-loop9.6 \
  -t evolution-go-build:0.7.2-loop9.6 .
docker run --rm evolution-go-build:0.7.2-loop9.6 go test ./...
```

Production rollout must use `stop-first`, retain the previous image locally and
take a PostgreSQL plus volume backup before updating the service.

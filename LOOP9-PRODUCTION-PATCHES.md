# Loop9 production patches

This branch records the Evolution Go source used by Loop9 production. It is based on upstream tag `0.7.0` and intentionally carries a small patch set that has not been merged upstream.

## Release

- Branch: `production/0.7.0-loop9`
- Version: `0.7.0-loop9.6`
- Production image: `evolution-go:0.7.0-loop9.6`
- Deployed: 2026-07-31

## Patch 1: respect `always_online`

### Symptom

After linking a WhatsApp account to Evolution Go, the official mobile app could stop showing push notifications even though notification permissions were enabled.

### Root cause

The `Connected` and `PushNameSetting` event handler always sent `PresenceAvailable` and always started `schedulePresenceUpdates`. This happened even when the instance had `always_online=false`. The scheduler later toggled the presence back to available, leaving the linked-device session online.

### Behavior after the patch

| `always_online` | Presence after connect | Periodic scheduler |
|---|---|---|
| `false` | `PresenceUnavailable` | Disabled |
| `true` | `PresenceAvailable` | Enabled |

The scheduler also reads the current instance setting before every cycle and stops if `always_online` was disabled after connection.

The offline branch also reapplies whatsmeow's passive linked-device mode after
the library's automatic active handshake and forces inactive delivery receipts.
This keeps the webhook mirror connected without presenting it as the foreground
WhatsApp client that competes with push notifications on the primary phone.

### Verification

For an instance configured with `always_online=false`, connection logs should contain:

```text
Marked self as unavailable (always online: false)
Passive linked-device mode enabled
```

They must not contain a later `Marked self as available` entry for the same connection. The instance remains connected; only its linked-device presence changes.

## Patch 2: passive linked-device notification mode

`PresenceUnavailable` alone does not undo the active device state sent by
whatsmeow immediately after a websocket connection. For instances with
`always_online=false`, the event handler now calls `SetPassive(true)` and
`SetForceActiveDeliveryReceipts(false)` after connection. It never calls
`MarkRead`; `read_messages=false` remains the required instance setting.

## Patch 3: reaction stanza IDs

The reaction service previously supplied the reacted message ID as `SendRequestExtra.ID` when sending the reaction. Reusing that ID could create a stanza conflict. The patched service lets whatsmeow generate the outgoing reaction stanza ID while the target message remains referenced inside the reaction payload.

## Patch 4: current WhatsApp Web version in the websocket handshake

### Symptom

Creating or reconnecting an instance never produced a QR code. The WhatsApp
websocket closed every attempt with:

```text
Client outdated (405) connect failure (client version: 2.3000.1035920091)
```

### Root cause

Evolution Go already fetched the current `client_revision` from
`https://web.whatsapp.com/sw.js`, but only copied it to
`store.DeviceProps.Version`. That field is used for linked-device registration.
The websocket handshake uses `store.BaseClientPayload.UserAgent.AppVersion`
and the global version/hash maintained by `store.SetWAVersion`, which therefore
kept the old version embedded in the vendored whatsmeow revision.

### Behavior after the patch

`applyWhatsAppVersion` applies the same validated version to all three
whatsmeow inputs:

- the global version and build hash;
- the websocket client payload;
- linked-device registration properties.

The current revision remains dynamic and cached for one hour. A WhatsApp Web
version change no longer requires rebuilding the image solely to change the
handshake version.

## Patch 5: recover a disconnected runtime client

`POST /instance/connect` previously treated any existing pointer as a running
client, even when `IsConnected()` was false. An explicit connect request
(`immediate=true`) now restarts that stale runtime via `ReconnectClient`.
Webhook-only setting updates (`immediate=false`) do not interrupt an instance
that is still starting.

## Patch 6: single QR client and secret-safe logs

The API normally calls `/instance/connect` and `/instance/qr` back to back.
Because `StartClient` runs in a goroutine, `/instance/qr` could observe the
runtime map a few milliseconds too early and start a second WhatsApp client for
the same instance. The QR handler now waits up to two seconds for the client
already started by `/instance/connect` before creating one itself.

Neither the generic whatsmeow event handler nor the dedicated QR channel print
the raw code. Those values are short-lived pairing credentials. QR persistence
and the sanitized `QRCode` webhook remain handled by the dedicated channel. A
regression test rejects the former console logging patterns.

## Patch 7: never return a stale QR after restart

An unpaired instance can retain the last QR in the database after its websocket
is restarted. That code belongs to the previous pairing session and is no
longer valid. `StartClient` now clears the stored QR before opening a fresh
pairing channel. The API therefore waits for and returns only the code generated
by the current websocket.

## Build and test

```bash
docker build \
  --build-arg VERSION=0.7.0-loop9.6 \
  -t evolution-go:0.7.0-loop9.6 .

docker build --target build -t evolution-go-build:0.7.0-loop9.6 .
docker run --rm evolution-go-build:0.7.0-loop9.6 go test ./pkg/...
```

Use a stop-first service update for WhatsApp workloads so the old and new tasks do not connect the same stored sessions concurrently:

```bash
docker service update \
  --image evolution-go:0.7.0-loop9.6 \
  --update-order stop-first \
  --update-parallelism 1 \
  --update-failure-action rollback \
  evolutiongo_api
```

Rollback by updating the service to
`evolution-go:0.7.0-presence-offline-20260715`.

## Maintenance rule

When rebasing onto a newer upstream release, re-evaluate all patches instead
of applying them blindly. The upstream event handler, whatsmeow version
handling or send semantics may have changed.

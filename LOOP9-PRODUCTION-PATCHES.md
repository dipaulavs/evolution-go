# Loop9 production patches

This branch records the Evolution Go source used by Loop9 production. It is based on upstream tag `0.7.0` and intentionally carries a small patch set that has not been merged upstream.

## Release

- Branch: `production/0.7.0-loop9`
- Version: `0.7.0-loop9.1`
- Production image: `evolution-go:0.7.0-presence-offline-20260715`
- Deployed: 2026-07-15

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

### Verification

For an instance configured with `always_online=false`, connection logs should contain:

```text
Marked self as unavailable (always online: false)
```

They must not contain a later `Marked self as available` entry for the same connection. The instance remains connected; only its linked-device presence changes.

## Patch 2: reaction stanza IDs

The reaction service previously supplied the reacted message ID as `SendRequestExtra.ID` when sending the reaction. Reusing that ID could create a stanza conflict. The patched service lets whatsmeow generate the outgoing reaction stanza ID while the target message remains referenced inside the reaction payload.

## Build and test

```bash
docker build \
  --build-arg VERSION=0.7.0-loop9.1 \
  -t evolution-go:0.7.0-loop9.1 .

docker build --target build -t evolution-go-build:0.7.0-loop9.1 .
docker run --rm evolution-go-build:0.7.0-loop9.1 \
  go test ./pkg/whatsmeow/service ./pkg/message/service
```

Use a stop-first service update for WhatsApp workloads so the old and new tasks do not connect the same stored sessions concurrently:

```bash
docker service update \
  --image evolution-go:0.7.0-loop9.1 \
  --update-order stop-first \
  --update-parallelism 1 \
  --update-failure-action rollback \
  evolutiongo_api
```

Rollback by updating the service to the previously deployed image tag.

## Maintenance rule

When rebasing onto a newer upstream release, re-evaluate both patches instead of applying them blindly. The upstream event handler or whatsmeow send semantics may have changed.

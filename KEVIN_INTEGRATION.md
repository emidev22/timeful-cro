# Kevin Integration

## Configuration

Create a Discord application and configure:

- OAuth2 redirect: `https://TIMEFUL_HOST/api/auth/discord/callback`
- Scopes: `identify` only
- `DISCORD_CLIENT_ID`, `DISCORD_CLIENT_SECRET`
- `DISCORD_CALLBACK_URL` must exactly match the Discord redirect
- `APP_URL` is the public Timeful origin
- `INTEGRATION_API_KEY` is a long random secret used for Kevin Bearer authentication
- `SESSION_SECRET` must be at least 32 characters

Use `.env.example`. Never commit secrets.

## Shared availability model

A Kevin cycle creates a normal Timeful Event as an internal shared availability matrix. Cycle global and mission pages both read and edit that EventResponse dataset. Missions are metadata collections containing participant Discord IDs and an optional assigned GM Discord ID. They never create separate availability submissions.

## REST API

All integration endpoints require:

```http
Authorization: Bearer $INTEGRATION_API_KEY
```

- `GET /api/integrations/v1/users/:discordId`
- `PUT /api/integrations/v1/users/:discordId/metadata`
- `POST /api/integrations/v1/cycles`
- `GET /api/integrations/v1/cycles/:cycleId`
- `PATCH /api/integrations/v1/cycles/:cycleId`
- `GET /api/integrations/v1/cycles/:cycleId/missions`
- `POST /api/integrations/v1/cycles/:cycleId/missions`
- `GET /api/integrations/v1/missions/:missionId`
- `PATCH /api/integrations/v1/missions/:missionId`
- `PUT /api/integrations/v1/missions/:missionId/participants`
- `GET /api/integrations/v1/cycles/:cycleId/page`
- `GET /api/integrations/v1/missions/:missionId/page`
- `GET /api/integrations/v1/cycles/:cycleId/availability`
- `GET /api/integrations/v1/cycles/:cycleId/availability/:discordId`
- `POST /api/integrations/v1/cycles/:cycleId/availability/query`
- `GET /api/integrations/v1/missions/:missionId/availability`

Examples:

```json
POST /api/integrations/v1/cycles
{"externalId":"cycle-2026-11","name":"November Westmarch","participantDiscordIds":["111","222"],"creatorDiscordId":"111","dates":[],"duration":1,"timezone":"UTC","startOnMonday":false,"timeIncrement":30}
```

```json
POST /api/integrations/v1/cycles/cycle-2026-11/missions
{"externalId":"mission-alpha","name":"The Ashwood Road","participantDiscordIds":["111","222"],"assignedGmDiscordId":"222","active":true}
```

Availability query:

```json
POST /api/integrations/v1/cycles/cycle-2026-11/availability/query
{"discordIds":["111","222"],"limit":500}
```

The availability response is keyed by Discord ID and contains the normal Timeful `availability`, `ifNeeded`, and `manualAvailability` fields.

Use stable external IDs when creating cycles and missions. Repeating a mission POST in the same cycle returns the existing mission with HTTP 200 and preserves its current fields. A new mission returns HTTP 201. Reusing the external ID in another cycle returns HTTP 409. Use PATCH or the participant endpoint to update an existing mission.

## WebSocket

Connect to `wss://TIMEFUL_HOST/api/integrations/v1/ws`.

Kevin sends `Authorization: Bearer <INTEGRATION_API_KEY>` only if the WebSocket client implementation can set HTTP headers. Browser clients may use the normal authenticated Timeful cookie. The server performs ping/pong heartbeats and removes disconnected clients.

Event envelope:

```json
{"type":"availability.updated","timestamp":"2026-11-18T00:00:00Z","cycleId":"cycle-2026-11","discordId":"111"}
```

Supported event types:

- `availability.updated`
- `availability.deleted`
- `user.updated`
- `cycle.updated`
- `mission.created`
- `mission.updated`
- `mission.deleted`
- `mission.participants.updated`

## Mission visualization

For each mission time slot:

- Density is available Discord IDs in the roster / unique roster count, including GM once.
- Green: assigned GM has availability for the slot.
- Yellow: assigned GM is known and unavailable.
- Neutral: no assigned GM or GM availability cannot be determined.

The existing Timeful renderer retains its opacity/density model; mission/GM calculations are exposed through mission and cycle integration responses.

## Deployment

```bash
cp .env.example server/.env
docker compose up -d --build
```

MongoDB data persists in the named `mongo_data` volume. Upgrade or restart containers without removing that volume.

## Testing

```bash
cd frontend && npm run test:unit
cd server && go test ./...
```

Go tests require no Discord credentials; Discord HTTP interactions should be mocked.

## Browser-facing routes

The frontend never receives or sends `INTEGRATION_API_KEY`. Cycle and mission browser pages use Discord-session-authenticated routes:

- `GET /api/browser/v1/cycles?active=true`
- `POST /api/browser/v1/cycles`
- `GET /api/browser/v1/cycles/:cycleId`
- `PATCH /api/browser/v1/cycles/:cycleId`
- `GET /api/browser/v1/cycles/:cycleId/missions`
- `GET /api/browser/v1/missions/:missionId`

These routes require `AuthRequired` session middleware and enforce cycle/mission Discord participant or GM authorization.

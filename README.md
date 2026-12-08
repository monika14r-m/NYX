# Nyx

**Capture together. Share instantly.**

NYX is a collaborative event-photo platform in active development. Its goal is to let a group create one private event space, join with an invite code, and contribute photos to a shared live gallery.

> **Project status:** backend foundation in progress. The current branch implements event creation, invite-code joining, participant-scoped event reads, JSON-file persistence, and automated Go checks. Photo uploads, live gallery updates, mobile clients, and cloud deployment are not implemented yet.

## Current implementation

- Create an event with a name and creator display name.
- Generate a unique event ID, invite code, and participant token.
- Join an event using its invite code.
- Read event details only when presenting a valid participant token.
- Persist event and participant records to a local JSON data file.
- Run formatting, unit tests, and static analysis in GitHub Actions.

## Run locally

Requires Go 1.23 or later.

```bash
go test ./...
go run ./cmd/nyx
```

The API listens on `:8080` by default. Set `NYX_ADDR` to change the bind address and `NYX_DATA_FILE` to change the persistence file.

## API (current)

### Health check

`GET /healthz`

### Create an event

`POST /api/v1/events`

```json
{
  "name": "College farewell",
  "createdBy": "Asha"
}
```

The response contains the event and the creator's `participantId`. Keep this token private.

### Join an event

`POST /api/v1/events/join`

```json
{
  "inviteCode": "A1B2C3D4",
  "displayName": "Mira"
}
```

The response contains the event and the new participant's `participantId`.

### Read event details

`GET /api/v1/events/{eventId}`

Send the participant token in the `X-Nyx-Participant` header. Participant tokens are not returned in event-read responses.

## Development roadmap

1. **Backend hardening:** database-backed persistence, migrations, stronger participant/session authentication, invite-code abuse controls, structured logging, and API contract tests.
2. **Photo pipeline:** validated image uploads, size limits, safe storage abstraction, metadata, thumbnails, and participant ownership.
3. **Live gallery:** event-scoped real-time updates with reconnect handling and delivery tests.
4. **Web client:** responsive event creation/join flow, upload queue, gallery, participant filters, and accessibility.
5. **Production readiness:** deployment configuration, observability, backups, privacy controls, rate limits, security review, and load testing.
6. **Mobile client:** only after the API and web experience are stable.

## Security and scope notes

This is an early development build, not a production-ready service. The participant token is a prototype access mechanism, not a substitute for a complete identity and session system. The JSON-file store is intended for local development and single-instance testing; it is not suitable for concurrent multi-instance deployment. Do not use sensitive or private event photos in a public deployment.

## Product principle

**One event. One gallery. Every perspective.**

# NYX

**Capture together. Keep every perspective.**

NYX is a collaborative event photo platform. Its first web experience combines a browser-based photo studio with the foundations for private, event-based sharing.

## Web Studio

The `web/` app brings the former SayCheeze photo booth into NYX and provides:
- Camera capture and local image upload
- Single-photo and three-frame photo-strip layouts
- Cinematic, creative and vintage effects
- Polaroid-style frames, captions and typography
- Sticker placement, undo and clear controls
- Downloadable PNG exports
- Responsive dark studio workspace

**Privacy and current scope:** Studio edits run locally in the browser. Photos are not uploaded to a NYX event gallery yet. The download action exports the finished image to the user's device.

## Event platform foundation

The Go API prototype provides event creation, invite-code joining and participant-scoped event reads. The current JSON store and participant token are prototype-grade; production authentication, durable database storage, photo uploads, live gallery updates and deployment hardening are not yet complete.

## Run locally

Serve the `web/` directory with any static web server. Camera access requires HTTPS or localhost.

Run the Go API with:

```bash
go run ./cmd/nyx
```

See [API workflow](docs/workflow.md), [architecture](docs/architecture.md) and [feature status](docs/features.md).

## Roadmap

1. Connect studio exports to private NYX event uploads.
2. Add participant identity and invite/QR join flows.
3. Add a shared event gallery with real-time updates.
4. Add durable object storage and production authentication.

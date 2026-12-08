# NYX

**Capture together. Keep every perspective.**

NYX is a collaborative event photo platform. Its first web experience combines a browser-based photo studio with the foundations for private, event-based sharing.

## Web Studio

The `web/` app consolidates and improves the former SayCheeze photo booth as NYX Studio. Its original photo-editing workflow is preserved and expanded with browser-side adjustments, a responsive workspace and clearer privacy messaging. It provides:
- Camera capture and local image upload
- Single-photo and three-frame photo-strip layouts
- Cinematic, creative and vintage effects
- Polaroid-style frames, captions and typography
- Sticker placement, undo and clear controls
- Downloadable PNG exports
- Responsive dark studio workspace

**Privacy and current scope:** Studio edits run locally in the browser. Photos are not uploaded to a NYX event gallery yet. The download action exports the finished image to the user's device.

## PixelRestore image restoration

The complete source tree from the former Visual Artifact Removal project is consolidated under `tools/pixelrestore/` as **PixelRestore**, including its app, CLI, core processing modules, optional ONNX adapters, tests, requirements, license and CI. It contains:
- OpenCV denoising, deblocking, sharpening and mask-based inpainting
- Optional user-supplied ONNX super-resolution and inpainting models
- Streamlit before/after workspace and PNG/ZIP export
- CLI batch processing and PSNR/SSIM metrics
- Synthetic-image tests; pretrained model weights are not bundled

Run it from the module directory with `pip install -r requirements-dev.txt`, optionally install `requirements-ui.txt`, then `streamlit run app.py`. See [PixelRestore documentation](tools/pixelrestore/README.md).

The NYX Studio includes a PixelRestore entry page at `web/pixelrestore.html`. The Python/Streamlit engine still runs locally and is not hosted by the static Pages site; the entry page states this clearly and links to the source and setup guide.

## Event platform foundation

The Go API prototype provides event creation, invite-code joining and participant-scoped event reads. The current JSON store and participant token are prototype-grade; production authentication, durable database storage, photo uploads, live gallery updates and deployment hardening are not yet complete.

## Run the NYX web studio locally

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

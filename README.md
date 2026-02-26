# Photo-To-WebP

A fast, open-source web application to convert images to WebP format. Runs locally — your images never leave your machine.

## Features

- **Multi-format support** — JPEG, PNG, GIF, BMP, TIFF
- **Quality control** — Adjustable quality slider with presets (Low, Medium, High, Max)
- **Lossless mode** — Preserve pixel-perfect quality when needed
- **Batch conversion** — Drop multiple files at once
- **Clipboard paste** — Paste screenshots directly
- **Output folder** — Pick a folder to auto-save converted files (Chromium browsers)
- **Dark mode** — Automatic system theme detection
- **Single binary** — All assets embedded, zero runtime dependencies

## Quick Start

**Prerequisites:** [Docker](https://docs.docker.com/get-docker/) and [Make](https://www.gnu.org/software/make/)

```bash
git clone https://github.com/siasalar/Photo-To-WebP.git
cd Photo-To-WebP
make run
```

Open [http://localhost:8080](http://localhost:8080) in your browser.

```bash
make stop   # stop the server
```

### Installing Make

| OS      | Command                                |
|---------|----------------------------------------|
| macOS   | `xcode-select --install`               |
| Ubuntu  | `sudo apt install make`                |
| Windows | `choco install make` or `scoop install make` |

## Available Commands

| Command      | Description                        |
|--------------|------------------------------------|
| `make run`   | Build and start the application    |
| `make stop`  | Stop the running application       |
| `make build` | Build the Docker image             |
| `make test`  | Run all tests                      |
| `make lint`  | Run Go linter                      |
| `make clean` | Remove containers and images       |
| `make help`  | Show all available commands        |

## Architecture

```
Photo-To-WebP/
├── main.go                  # HTTP server and API handler
├── internal/converter/      # Image → WebP conversion logic
├── web/                     # Frontend (embedded in binary)
│   ├── index.html
│   ├── css/style.css
│   └── js/app.js
├── Dockerfile               # Multi-stage build
├── docker-compose.yml
└── Makefile
```

**Stack:** Go standard library HTTP server, `chai2010/webp` for encoding, vanilla HTML/CSS/JS frontend. All static assets are embedded into the binary via `go:embed`.

## API

### `POST /api/convert`

Convert an image to WebP format.

**Request:** `multipart/form-data`

| Field      | Type    | Default | Description                  |
|------------|---------|---------|------------------------------|
| `image`    | file    | —       | Image file to convert        |
| `quality`  | integer | `80`    | Output quality (1–100)       |
| `lossless` | string  | `false` | `"true"` for lossless output |

**Response:** `image/webp` binary with `Content-Disposition` header.

**Example:**

```bash
curl -X POST http://localhost:8080/api/convert \
  -F "image=@photo.jpg" \
  -F "quality=80" \
  -o photo.webp
```

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

[MIT](LICENSE)

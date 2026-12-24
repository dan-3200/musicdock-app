<p align="center">
  <img src="./img/appicon.png" alt="MusicDock icon" width="112">
</p>

<h1 align="center">MusicDock</h1>

<p align="center">
  A desktop music player for finding, queuing, and playing audio from YouTube.
</p>

<p align="center">
  <a href="https://github.com/DAN-3200/musicdock-app/releases/latest"><strong>Download MusicDock</strong></a>
  · <a href="#development">Build from source</a>
</p>

## Description

MusicDock pairs a Go backend with a React and TypeScript interface using Wails. Search for music, build a queue, and control playback with autoplay, shuffle, and repeat. You can also save a track as an `.m4a` file.

The Go backend handles search and audio streaming directly. You can use the app without configuring a YouTube API key or installing `yt-dlp`.

## Installation

Download the archive for your platform from [GitHub Releases](https://github.com/DAN-3200/musicdock-app/releases).

| Platform | Archive | Executable |
| --- | --- | --- |
| Linux x86-64 | `MusicDock-linux-amd64.tar.gz` | `MusicDock` |
| Windows x86-64 | `MusicDock-windows-amd64.zip` | `MusicDock.exe` |

On Linux, extract the archive and launch the executable from its directory. MusicDock uses GTK 4 and WebKitGTK 6.0.

```bash
tar -xzf MusicDock-linux-amd64.tar.gz
./MusicDock
```

On Windows, extract the ZIP and open `MusicDock.exe`. The app uses Microsoft Edge WebView2.

## Development

Use Go 1.26 or newer, Node.js 24, Bun 1.4.2, and Wails CLI 3.2.0. For a native build on Ubuntu 24.04, install the same development libraries used by the release workflow.

```bash
sudo apt-get install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev libsoup-3.0-dev libx11-dev
```

Clone the repository and start the development session.

```bash
git clone https://github.com/DAN-3200/musicdock-app.git
cd musicdock-app
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
wails3 task dev
```

Build and run a production executable on your current platform.

```bash
wails3 build
wails3 task run
```

### Android development

On Windows, install a JDK, the Android SDK with platform 36 and build-tools, and Android NDK 26.3.11579264. Set `ANDROID_HOME` (or `ANDROID_SDK_ROOT`) and, if needed, `JAVA_HOME`. Build a debug APK from the project root:

```powershell
./build/android/build.ps1
```

The debug APK is written to `build/android/app/build/outputs/apk/debug/app-debug.apk`. Pass `-Architecture amd64` for an x86-64 emulator. Android support requires device testing; downloading to a user-selected file is currently unavailable on Android because its native save dialog is not supported by Wails.

The [release workflow](./.github/workflows/release.yml) builds the Linux and Windows archives when changes reach `master`. The production binary embeds the frontend assets.

## Project layout

```text
cmd/                     Application entry point and dependency wiring
frontend/src/features/   Discovery, library, playback, and settings
internal/application/    Use cases organized by discovery, playback, and download
internal/infrastructure/ YouTube, suggestions, Wails bindings, and audio HTTP serving
build/                   Platform assets and packaging tasks
```

### Search result

The search use case returns this model to the frontend. Its URL is used when the user queues a track or saves its audio. [Search DTO](./internal/application/discovery/search/dto.go)

```go
type VideoResult struct {
    ID        string `json:"id"`
    Title     string `json:"title"`
    Thumbnail string `json:"thumbnail"`
    Url       string `json:"url"`
}
```

### Checks

Run the checks from the repository root after building the frontend so Go can embed its assets.

```bash
go test ./...
go tool -modfile=golangci-lint.mod golangci-lint run . ./cmd ./internal/...
(cd frontend && bun run lint)
```

## Links

- [Go](https://go.dev/)
- [Wails](https://wails.io/)
- [React](https://react.dev/)
- [Vite](https://vite.dev/)

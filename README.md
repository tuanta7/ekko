<p align="center">
  <img src="./build/appicon.png" alt="Ekko" width="128" height="128">
</p>

<h1 align="center">Ekko</h1>

<p align="center">
  A floating overlay that transcribes what your machine hears, entirely on your computer.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/status-development-orange" alt="Status">
  <img src="https://img.shields.io/badge/lang-Go-blue" alt="Language">
  <a href="https://github.com/tuanta7/ekko/actions/workflows/ci.yml"><img src="https://github.com/tuanta7/ekko/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
</p>

<p align="center">
  <img src="./assets/demo.png" alt="Ekko transcribing a call" width="560">
</p>

## Features

- **Local and private**: speech-to-text runs on-device with [whisper.cpp](https://github.com/ggerganov/whisper.cpp). No audio leaves your machine.
- **Live captions**: provisional text appears while you speak and settles into timestamped lines.
- **Any audio source**: your microphone, or everything your computer plays (calls, videos, meetings).
- **Stays out of the way**: a small always-on-top panel with no Dock icon, controlled from the menu bar.
- **Hidden from screen sharing**: on macOS the panel is left out of screen shares and recordings (best effort, see [macOS notes](docs/macOS.md)).

## Quick start

```sh
git clone --recursive https://github.com/tuanta7/ekko.git && cd ekko
make setup            # system dependencies, Wails v3, whisper.cpp
make download-model   # small English model into assets/ggml/
make dev
```

Pick an audio source in the panel and press play.

## Docs

- [Development](docs/development.md): requirements, models, project layout
- [macOS](docs/macOS.md): capturing system audio, permissions, screen-share hiding
- [Linux](docs/linux.md): packaging and installing

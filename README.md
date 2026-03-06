# getvideo

A TUI app for downloading videos, extracting metadata, and transcribing with mlx-whisper.

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea).

## Install

```bash
go install github.com/dkh-ai/getvideo@latest
```

## Prerequisites

- [yt-dlp](https://github.com/yt-dlp/yt-dlp) -- video downloader
- [ffmpeg](https://ffmpeg.org) -- audio extraction
- [mlx-whisper](https://github.com/ml-explore/mlx-examples) -- transcription (optional, Apple Silicon)

## Usage

```bash
getvideo                                    # interactive URL input
getvideo https://youtube.com/watch?v=ID     # direct download
getvideo ~/getvideo/folder-name             # resume from folder
```

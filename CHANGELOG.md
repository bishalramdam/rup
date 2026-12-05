# Changelog

All notable changes to रूप are listed here. Versions follow
[semantic versioning](https://semver.org): while the major number is 0, the
widgets and modules may still change between minor versions.

## [Unreleased]

### Added
- `build-android.sh` takes `NAME=` (the name under the launcher icon) and
  `VERSION=` (the app version, `major.minor.patch.code`).

### Changed
- The बोली app moved to its own repo,
  [bishalramdam/boli](https://github.com/bishalramdam/boli), with its design
  docs. `examples/` keeps the small demos; the README links to बोली as an
  app built with रूप.

## [0.1.0] - 2026-12-05

The first public release. Needs **रत्न v0.1.0**.

### Framework
- Flutter's idea in रत्न: a view function returns the widget tree (plain
  शब्दकोशहरू); after every tap or keystroke रूप calls it again and redraws.
- The same `.ra` file runs in a desktop window and as an Android app.
- Widgets: text, buttons, text fields, rows and columns, scrolling lists,
  padding, boxes, tabs, sliders, radio buttons, icons, overlays and a theme,
  drawn by Gio with a built-in Devanagari font (Noto Sans Devanagari).
- Errors in handlers show on a red screen with the रत्न line number.

### Platform modules (Nepali रत्न modules; apps never see Java or JNI)
- `भण्डार`: storage that survives Android killing the app.
- `जाल`: HTTP with JSON, files, a response cache, multipart forms and
  streamed answers (Server-Sent Events).
- `आवाज` (sound), `माइक` (microphone), `तस्बिर` (photo picker and camera),
  `फाइल` (any file), `समय` (time).

### Tools
- `ratna-rup app.ra` opens an app in a window; `check` and `shot` run it
  without a window, replay taps and typing, and print the widget tree or a PNG.
- `build-android.sh` builds a `.ra` file or a folder app into an APK.
- A Claude Code plugin (`agent-plugin/`) that teaches coding agents to build रूप apps.
- `ratna-rup -version`.

### Examples
- `गन्ती.ra` (counter), `नमस्ते.ra` (a greeting as you type), `किनमेल.ra` (shopping list), and
  `बोली/`, a Nepali voice, story and chat app on the Tarka API.

### Third-party code
- Gio v0.10.3 in `third_party/gioui.org`, with a one-line fix for Devanagari
  vowel signs (`third_party/PATCHES.md`). Gio is licensed
  Unlicense OR MIT.

[0.1.0]: https://github.com/bishalramdam/rup/releases/tag/v0.1.0

---
name: rup-app
description: Build or change an app in रूप (rup), the Flutter-like UI framework for the Nepali-language रत्न (Ratna) — .ra files that start with `"रूप" ल्याउ`. Use when asked to make a रूप/rup app, screen or widget, a Nepali-language app, or an Android APK from a .ra file.
---

# Building a रूप app

A रूप app is one `.ra` file. A view function returns a widget tree; after
every tap or keystroke, रूप calls it again and redraws (Flutter's
*UI = f(state)*). You work **headless**: `ratna-rup check` prints the widget
tree as text, `ratna-rup shot` draws it to a PNG you read like any image.

## Steps

### 1. Tools ready

Run `ratna-rup help`. Done when it prints a usage text.

If the command is missing: the रूप source (`github.com/bishalramdam/rup`)
must sit next to रत्न's (`github.com/bishalramdam/ratna`) in one folder.
From the `rup` folder, run `go install ./cmd/ratna-rup` (needs Go and, on a
Mac, Xcode's command-line tools).

### 2. Learn the language

Read [`reference/ratna.md`](reference/ratna.md) and
[`reference/widgets.md`](reference/widgets.md) in full before writing
code. रत्न is not Python or Ruby with Nepali words: its statements end
with the verb, and its traps (state, keywords, lists) break apps silently.
Done when you have read both files this session.

### 3. Write the app

Start from this shape and keep it:

```
रूप = "रूप" ल्याउ

# All changing data lives in ONE शब्दकोश. Handlers change its keys.
अवस्था = {गन्ती: ०}

काम दृश्य()
  रूप.केन्द्र(रूप.ठाडो([
    रूप.पाठ(अवस्था.गन्ती, {आकार: ४८}),
    रूप.बटन("+ थप", काम() अवस्था.गन्ती += १ सकियो)
  ], {मिलान: "बीच"}))
सकियो

रूप.चलाउ("शीर्षक", दृश्य)
```

Write labels, hints and messages in Nepali unless the user asks otherwise.
Name the file in Nepali or English, ending in `.ra`.

### 4. Check until clean

```sh
ratna-rup check app.ra
```

Done when it exits 0 and the printed tree has the widgets you intended.
Errors are Nepali and name the line: `✗ लाइन ७: …`. Fix the line and run
again. If the tree is missing something, your `दृश्य` didn't return it.

### 5. Drive every interaction

Replay each thing a user can do, as actions on the command line, in order:

```sh
ratna-rup check app.ra --type "नयाँ सामान=चिनी" --tap "थप्नुहोस्"
```

- `--tap "लेबल"` presses the first button with exactly that label.
- `--type "संकेत=पाठ"` types into the इनपुट whose hint is exactly संकेत
  (split at the first `=`, so hints must not contain `=`).

After each run, read the tree: did the state change the way the user
expects? Exit 1 with `✗ रातो स्क्रिन: …` means a handler crashed. Try the bad
inputs too (empty, letters in a number field). If the app saves data, add
`--store /tmp/<name>-store` to one run that changes data and to a second
run with no actions: the second tree must show the saved data. Done when
**every button and every इनपुट** has been exercised by at least one run
that exits 0 with the expected tree, and saving (if any) survived a reopen.

### 6. Look at it

```sh
ratna-rup shot app.ra screen.png [same actions…]
```

Open the PNG and look. Check that the Devanagari reads correctly, nothing
overlaps or is cut off, and spacing looks deliberate. Done when you have
looked at a screenshot of every distinct screen state (empty, filled,
after the main action) and fixed what looked wrong.

### 7. Hand over

Tell the user the file path and how to open it: `ratna-rup app.ra` opens a
window. For a phone, follow [`reference/android.md`](reference/android.md)
only when the user asks for Android or an APK.

## Rules that keep apps working

- **State in one शब्दकोश** (`अवस्था.x = …`, `अवस्था.x += १`). Assigning a
  plain variable inside `काम नाम()` or inside a handler made in it creates
  a new local; the screen never changes.
- **Closures in loops see the last value.** A per-row button made inside
  `मा हरेक` acts on the last row. Make rows in a helper `काम लहर(क, व)`;
  see the loop trap in `reference/ratna.md`.
- **`संख्या` stops the program on bad text.** Check input with the
  `अङ्क_मात्र?` recipe in `reference/ratna.md` before converting.
- **Controlled text fields:** `रूप.इनपुट(संकेत, काम(पाठ) अवस्था.क = पाठ सकियो, अवस्था.क)`.
  Pass the third value, so setting `अवस्था.क = ""` clears the field.
- **Unique button labels** when a test must tap a specific one; `--tap`
  takes the first match.
- **Saved data:** `"भण्डार" ल्याउ` keeps values when the app closes
  (Android kills background apps). See `reference/widgets.md`.
- **One file, or a folder.** A single `.ra` works anywhere. For tabs or
  bigger apps use a folder with `मुख्य.ra` (see `reference/widgets.md`,
  "Apps with several files"); `build-android.sh` takes the folder.
- **No emoji**: there is no emoji font; they draw as boxes.

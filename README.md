# रूप: a Flutter-like UI framework for रत्न

रूप ("form, appearance") lets you write app screens in रत्न. The same `.ra`
file runs in a window on your computer and as an Android app.

```
रूप = "रूप" ल्याउ
अवस्था = {गन्ती: ०}

काम दृश्य()
  रूप.केन्द्र(रूप.ठाडो([
    रूप.पाठ(अवस्था.गन्ती, {आकार: ६४}),
    रूप.बटन("+ थप", काम() अवस्था.गन्ती += १ सकियो)
  ], {मिलान: "बीच"}))
सकियो

रूप.चलाउ("गन्ती", दृश्य)
```

## The idea (from Flutter): the screen is a function of the state

```
   अवस्था (state)  ──►  दृश्य()  ──►  widget tree  ──►  Gio draws pixels
        ▲                (your code)    (शब्दकोशहरू)       (window / phone)
        │                                                     │
        └──────────── event handler (काम) ◄── tap, typing ────┘
                      changes अवस्था, then रूप calls दृश्य() again
```

1. `दृश्य` is an ordinary रत्न function. It returns a tree of widgets.
2. A widget is only a description: `रूप.पाठ("x")` returns
   `{किसिम: "पाठ", मान: "x"}`. Nothing is drawn yet.
3. रूप draws the tree. When you tap a button or type, its handler runs.
4. After every handler, रूप calls `दृश्य()` again and redraws.
   There is no `setState`: changing the state is enough.

Keep the state in a शब्दकोश (`अवस्था.गन्ती += १`). A handler written as
`काम() … सकियो` can always change a शब्दकोश's keys.

## Widgets

| Widget | Flutter | What it does |
|---|---|---|
| `पाठ(मान)`, `पाठ(मान, शैली)` | `Text` | text. शैली: `आकार` (size), `रङ` (colour), `मोटो` (bold), `बीचमा` (centred) |
| `बटन(लेबल, काम)` | `ElevatedButton` | a button; `काम()` runs on tap |
| `इनपुट(संकेत, काम)`, `इनपुट(संकेत, काम, पाठ)` | `TextField` | a one-line text field; `काम(पाठ)` runs after every change. With `पाठ` it always shows that text: keep it in the state, and set it to `""` to clear the field |
| `ठाडो([…])`, `ठाडो([…], शैली)` | `Column` | children top to bottom. शैली `{मिलान: "सुरु" \| "बीच" \| "अन्त्य"}` |
| `तेर्सो([…])`, `तेर्सो([…], शैली)` | `Row` | children left to right |
| `स्क्रोल([…])` | `ListView` | a column that scrolls |
| `केन्द्र(विजेट)` | `Center` | centres its child |
| `फैलिने(विजेट)` | `Expanded` | inside ठाडो/तेर्सो: takes the space that is left |
| `ठाउँ(नाप)` | `SizedBox` | empty space, नाप dp |
| `किनारा(नाप, विजेट)` | `Padding` | space around the child |
| `बाकस(शैली, विजेट)` | `Container` | a box. शैली: `पृष्ठभूमि` (background), `भित्र` (padding), `गोलाइ` (corner radius) |
| `चलाउ(शीर्षक, दृश्य)` | `runApp` | opens the app; returns when it closes |

Colours: `"#1976d2"`, or a Nepali name: कालो, सेतो, रातो, हरियो, निलो,
पहेंलो, सुन्तला, बैजनी, गुलाबी, खैरो, खरानी.

## Platform modules

Phone features come as Nepali रत्न modules, so an app never sees Java,
JNI or the NDK (see `docs/ARCHITECTURE.md`, rule 3).

| Module | What it does | Android layer |
|---|---|---|
| `भण्डार` (storage) | `राख(साँचो, मान)`, `पढ(साँचो, पूर्वनिर्धारित)`, `हटाउ(साँचो)`: keeps text, numbers, सही/गलत, खाली, lists and शब्दकोश after the app closes | 1 (files through Go) |

Android may kill an app in the background at any time, and then everything
in memory is gone. Save what matters with `भण्डार`; `examples/गन्ती.ra`
shows how. Data lives in the app's private folder on Android, and in
`~/Library/Application Support/ratna-rup/<app>/` on a Mac.

If a handler or `दृश्य` fails, the app shows the error on a red screen, like
Flutter's error screen. If `दृश्य` fails before the window opens, the
program stops with the error, like any रत्न program.

## Run it

रूप needs रत्न's source next to it, because `go.mod` points there
(`replace ratna => ../ratna`):

```
Compiler and Interpreter/
├── ratna/     the language (रूप uses only its public package, ratna/api)
└── rup/       this project
```

On the computer (from this folder):

```sh
go run ./cmd/ratna-rup examples/गन्ती.ra
```

On Android:

```sh
go install gioui.org/cmd/gogio@latest                      # once
ARCH=arm64 ./build-android.sh examples/गन्ती.ra np.ratna.ganti
adb install -r build/np.ratna.ganti.apk                     # phone with USB debugging on
```

`build-android.sh` needs the Android SDK and NDK (`ANDROID_HOME`, default
`~/Library/Android/sdk`) and a JDK. Without `ARCH`, the APK contains all four
CPU types (~23 MB, for emulators too); `ARCH=arm64` is for phones (~5.5 MB).

## How it is built

Read [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) first: it explains how
Android works for a language like रत्न, and the rules रूप follows.


```
┌─ APK ────────────────────────────────────────────────────────────┐
│ classes.dex (25 KB)  GioActivity: the thin Java shell, from Gio  │
│ lib/arm64-v8a/libgio.so                                          │
│   Go runtime + रत्न engine + रूप + app.ra (built in with embed)  │
└──────────────────────────────────────────────────────────────────┘
```

| File | What |
|---|---|
| `rup.go` | the `रूप` module: widget functions (they build शब्दकोशहरू), `चलाउ` |
| `app.go` | the renderer-independent core: the tree, rebuilding, handlers, `Post` |
| `render_gio.go` | the Gio renderer: draws a tree, keeps widget state, the built-in font |
| `window.go` | the real window and its event loop; `Main` |
| `store.go` | the `भण्डार` platform module |
| `architecture_test.go` | checks the rules in `docs/ARCHITECTURE.md` |
| `run.go` | run a रत्न program with रूप available (through `ratna/api`) |
| `cmd/ratna-rup/` | the desktop runner |
| `build-android.sh` | makes a tiny `main` package with the app built in, then runs `gogio` |
| `fonts/` | Noto Sans Devanagari (SIL Open Font License, `fonts/OFL.txt`) |

Some design notes:

- **Its own project, behind a public API.** रूप is a separate repository and
  Go module, so रत्न itself still needs no libraries. It uses only
  `ratna/api`, रत्न's public door: value types, error helpers,
  `RegisterNative` and `Run`. रत्न's `internal/` packages can change freely
  without breaking रूप, as long as `ratna/api` stays the same.
- **Gio, not Fyne.** Gio redraws from a description every frame. That matches
  Flutter's "rebuild the tree" model: रूप walks the tree each frame and
  needs no diffing.
- **One goroutine for रत्न.** The engines are not thread-safe. Gio takes the
  main goroutine (macOS and Android require it). The रत्न program, and every
  handler, run on one other goroutine. Work from any other thread is handed
  over with `App.Post` and runs at the next frame.
- **A built-in Devanagari font,** and no system fonts, so text looks the same
  everywhere. Its shaping handles conjuncts (क्ष, त्र, ज्ञ, श्री) and reph
  (र्क).

## Testing

```sh
go test -race ./...                                   # the apps, errors, storage, architecture rules
RUP_SHOTS=build/shots go test -run Screenshot ./      # draw the examples to PNG files
```

The tests run the apps without a window. They tap buttons through Gio's
`Clickable.Click`, and they draw on the GPU with `gioui.org/gpu/headless`.

## Limits of this first version

- **State belongs to a position.** Like Flutter widgets without keys, a text
  field's text belongs to its place in the tree (a path such as `r/0/2`).
  If a rebuild moves the field elsewhere, it gets the text of that place.
- **Android apps are one file.** `"./x.ra" ल्याउ` is not available inside an
  APK yet. Standard-library modules (`"गणित" ल्याउ` …) work.
- **No emoji font,** so emoji show as a box.
- **Tested on one phone so far** (Android 17, arm64): all three examples,
  taps, typing, `भण्डार` after a force-stop, and the system bar colours.
  Typing with a Nepali keyboard still needs a person to try it (`adb` can
  only type English letters).
- **Not built yet:** images, check boxes, navigation between screens, Android
  features such as notifications.

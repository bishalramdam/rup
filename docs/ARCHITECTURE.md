# रूप architecture: the mental model

Read this before changing रूप. It explains how Android works for a language
like रत्न, where रूप sits, and the rules that keep रूप able to grow.

## 1. Android gives native code three layers

```
┌──────────────────────────────────────────────────────────────────────┐
│ 3. Java framework API: the FULL Android platform                     │
│    Activity, widgets, notifications, permissions, Intents, WebView,  │
│    location, Bluetooth, contacts … (thousands of classes)            │
└───────────────▲──────────────────────────────────────────────────────┘
                │  JNI = the door from C/Go into Java (no features by itself)
┌───────────────┴──────────────────────────────────────────────────────┐
│ 2. NDK C API: a SMALL, chosen part of Android, directly in C         │
│    camera, audio, OpenGL/Vulkan, sensors, input, assets, media,      │
│    logging, NativeActivity                                           │
├──────────────────────────────────────────────────────────────────────┤
│ 1. Linux + C library (Bionic): plain Linux, like on any computer     │
│    files, threads, sockets, memory, time (what Go uses)              │
└──────────────────────────────────────────────────────────────────────┘
```

| Layer | What it is | Who made it |
|---|---|---|
| 1. Linux + Bionic | normal operating-system functions | Linux + Android's libc |
| 2. NDK C API | Android features with a C interface | Google, only for speed-critical areas |
| JNI | a bridge: C calls Java objects, Java calls C | part of Java; not Android-specific |
| 3. Java framework | the whole Android platform | Google; the main API |

**Why two APIs for one phone?** Both are clients of the same system
services. The camera, notifications and windows are managed by separate
system processes, and apps talk to them through Binder (Android's messages
between processes):

```
  your app process                               system processes
 ┌──────────────────────┐                     ┌─────────────────────┐
 │ Java API (big)  ─────┼──── Binder ────────►│ system_server       │
 │                      │                     │  (notifications,    │
 │ NDK C API (small) ───┼──── Binder ────────►│   windows, …)       │
 │                      │                     │ cameraserver        │
 └──────────────────────┘                     │ audioserver         │
                                              └─────────────────────┘
```

Google maintains one full client, in Java, and a C client only where speed
matters. So **Android = Linux + system services + a Java front door + a
smaller C side door.**

## 2. The recipe every non-Java language follows

1. **Code in the app process:** compile to a native `.so`, or put the
   language's VM in a `.so`.
2. **A door to the platform:** the NDK C API for the fast parts, a JNI
   bridge for everything else.
3. **A screen:** draw it yourself, or drive real Android widgets through
   the bridge.

| Project | 1. Code in the process | 2. Door | 3. Screen |
|---|---|---|---|
| Flutter (Dart) | Dart compiled to native + a C++ engine | "platform channels" over JNI | draws every pixel |
| React Native (JS) | JS interpreter (Hermes) in a `.so` | bridge over JNI | real Android widgets |
| Unity (C#) | C# compiled to native (IL2CPP) | JNI plugins | draws itself |
| Kivy / BeeWare (Python) | Python interpreter in a `.so` | JNI (pyjnius, Chaquopy) | draws itself / real widgets |
| Fyne / Gio (Go) | Go compiled to native | small JNI shell | draws itself |
| **रूप (रत्न)** | **रत्न VM + रूप in a `.so` (Go)** | **Go for layer 1; JNI via Gio for layer 3** | **draws itself (Gio); real widgets later** |

रत्न is in the same situation as React Native and Kivy: an interpreter for
a language, packed into a native library, with a bridge to Java.

## 3. Where रूप is today

```
 Step                     रूप                                 Status
 1. Code in the process   रत्न VM + रूप in libgio.so          ✅
 2. Door, layer 1         Go's standard library               ✅ used by भण्डार (storage)
    Door, layer 2         NDK through cgo                     ⏳
    Door, layer 3         JNI through Gio's app.JavaVM()      ✅ आवाज: android.media.MediaPlayer
                          and the View (AndroidViewEvent)     ✅ माइक: requestPermissions +
                                                                 MediaRecorder (Ogg/Opus)
                                                              both tested on a phone
 3. Screen                Gio draws every pixel               ✅ (Flutter style)
                          real Android widgets                ⏳ path D (React Native style)
```

How the code maps onto the model:

```
 rup.go        widget functions → the tree (pure description)     ┐ renderer-
 app.go        App: rebuild, handle, settle, Post (the queue)     ┘ independent
 render_gio.go one renderer of the tree (Gio, draws pixels)       ← path D = a sibling file
 window.go     the Gio window loop, on the रत्न goroutine
 headless.go   the same app without a window: check/shot for agents and tests
 store.go      भण्डार: a platform module (layer 1)
 net.go        जाल: HTTP on its own goroutine, answers via App.Post (rule 2)
 audio*.go     आवाज: JNI MediaPlayer on Android (layer 3), afplay/ffplay elsewhere
 mic*.go       माइक: JNI permission dialog + MediaRecorder (layer 3), ffmpeg elsewhere
 third_party/  Gio with a Devanagari fix (PATCHES.md)
```

## 4. Rules that keep रूप able to grow

1. **The widget tree is a pure description.** A widget is a शब्दकोश such as
   `{किसिम: "बटन", मान: "थप", काम: …}`. No renderer types (Gio or Android)
   ever go into the tree or into the रत्न API. Only the renderer (`ui.go`)
   knows how to draw.

   This is what makes path D a second renderer, not a rewrite, the way
   React has React DOM and React Native for one tree:

   ```
                           ┌─► ui.go      Gio draws pixels         (today)
   दृश्य() ─► widget tree ─┤
    (रत्न)   (description)  └─► native.go  JNI → real Android widgets (path D)
   ```

2. **One goroutine runs रत्न.** The engines are not thread-safe. Gio owns
   the main thread, and Android calls Java callbacks on its UI thread. Every
   event, from any door, must be *posted* to the रत्न goroutine. A
   callback must never call into रत्न directly.

3. **Platform features are रत्न modules with a Nepali API,** whatever layer
   they come from. Example: `सूचना = "सूचना" ल्याउ` for notifications. The
   app author never sees JNI, NDK or Java. Choose the lowest layer that
   works: Go (layer 1) before NDK (layer 2) before JNI (layer 3).

4. **रूप uses only `ratna/api`.** Never import `ratna/internal/…`. If रूप
   needs more from the language, add it to `ratna/api` deliberately.

5. **Every feature works on the desktop too,** or fails with a clear Nepali
   message there. Fast testing on a computer is one of रूप's main strengths.

## 5. Checked by tests

`architecture_test.go` keeps the rules from slipping:

| Rule | Test |
|---|---|
| 1. The core knows no renderer | `TestCoreHasNoRenderer`: `app.go` and `rup.go` must not import Gio |
| 1. The tree is plain रत्न values | `TestTreeIsPlainRatnaValues` |
| 2. Other threads only post | `TestPostFromOtherGoroutines` (run with `-race`) |
| 3. Platform modules, lowest layer | `TestStoreSurvivesRestart`, `TestStoreRejectsFunctions` |
| 4. Only `ratna/api` | the Go compiler: `internal/` can't be imported from here |
| 5. Works on the desktop | every test runs on the computer |

## 6. Possible next steps, in order

1. ✅ Run the APKs on a real phone (done 2026-12-02, Android 17). Lessons
   from the device, which the desktop could not show:
   - System bar colours must be set after the first frame: Android applies
     GioView's old-style UI flags when the view attaches, undoing an
     earlier request (`window.go`). Check with
     `adb shell dumpsys window windows` → `apr=LIGHT_STATUS_BARS`.
   - Apps need a way to set a text field, not only read it: the
     controlled `इनपुट(संकेत, काम, पाठ)`.
2. A small JNI bridge (layer 3) through `app.JavaVM()`, proved with one
   feature, such as a toast or a notification, behind a Nepali module.
   Its Java callbacks reach रत्न through `App.Post`.
3. More widgets in the Gio renderer: images, check boxes, navigation.
4. Path D: a native-widget renderer for the same tree, if real Android
   widgets (system look, the Nepali keyboard in real text fields) turn out
   to matter more than drawing everything the same way everywhere.

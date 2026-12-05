# Building and installing the Android app

Do steps 1–6 of the skill first: an APK of a broken app is a broken app.

## Build

From the `rup` source folder:

```sh
ARCH=arm64 ./build-android.sh /path/to/app.ra np.ratna.<name>
```

- `np.ratna.<name>` is the app id: Latin letters, digits, dots. Each app
  needs its own id, or it replaces the other app on the phone.
- The APK lands in `build/np.ratna.<name>.apk` (about 6 MB). Without
  `ARCH=arm64` it also holds emulator CPUs (about 23 MB).
- Needs the Android SDK and NDK (`ANDROID_HOME`, default
  `~/Library/Android/sdk`), a JDK, and gogio
  (`go install gioui.org/cmd/gogio@latest`). The script says what is missing.

Done when the script prints `✓ build/<id>.apk`.

## Install and check on a phone

The phone needs Developer options → USB debugging (or Wireless debugging)
turned on, and `adb devices` must list it as `device`.

```sh
adb install -r build/np.ratna.<name>.apk
adb shell monkey -p np.ratna.<name> -c android.intent.category.LAUNCHER 1   # start it
adb exec-out screencap -p > phone.png                                        # look at it
```

- If `adb` says "more than one device", one phone is often listed twice
  (by IP and by mDNS name): set `ANDROID_SERIAL=<ip:port>`.
- `adb shell input tap X Y` taps (pixel coordinates of the phone's
  screen); `adb shell input text` types English letters only. Nepali
  typing must be tried by a person on the phone.
- Remove the app afterwards if the user wants: `adb uninstall np.ratna.<name>`.

## App icon

Put a 1024×1024 `appicon.png` in the app folder; `build-android.sh` passes it
to gogio, which makes the adaptive launcher icon from it. Launchers crop it to
a circle or squircle and show only about the middle 60%, so fill the whole
square with the background and keep the symbol in the centre. Example:
`appicon.svg` (the source) → `appicon.png` in the बोली app
(https://github.com/bishalramdam/boli).

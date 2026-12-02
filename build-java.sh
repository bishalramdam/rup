#!/bin/sh
# Compile रूप's Android Java (java/) into camera_android.jar, next to the Go
# files: gogio puts every .jar of the package into the APK. Run after
# changing anything in java/. Needs a JDK and the Android SDK.
set -e
cd "$(dirname "$0")"
: "${ANDROID_HOME:=$HOME/Library/Android/sdk}"
JAR=$(ls -d "$ANDROID_HOME"/platforms/android-*/android.jar | sort -V | tail -1)
TMP=$(mktemp -d)
javac --release 11 -nowarn -classpath "$JAR" -d "$TMP" java/org/ratna/rup/*.java
jar cf camera_android.jar -C "$TMP" .
/bin/rm -rf "$TMP"
echo "✓ camera_android.jar"

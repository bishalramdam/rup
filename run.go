package rup

import "ratna/api"

// Run runs a रत्न program with the रूप module available (call Register
// first). dir is where "./x.ra" ल्याउ looks for files: "" on Android, where
// the app is one file built into the APK. It returns the process exit code.
func Run(src, dir string) int { return api.Run(src, dir) }

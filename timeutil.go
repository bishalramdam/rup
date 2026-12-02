package rup

import (
	"time"

	"ratna/api"
)

// समय (time): today's date, for forms that need it (such as the consent
// date of a voice clone). Layer 1.
//
//	समय = "समय" ल्याउ
//	समय.आज()     "2026-12-02" (ISO 8601, the phone's local date)
const timeModule = "समय"

func registerTime() {
	api.RegisterNative(timeModule, "आज", func(c api.Caller, line int, args ...api.Object) api.Object {
		if err := arity(line, "समय.आज", args, 0, 0); err != nil {
			return err
		}
		return &api.String{Value: now().Format("2006-01-02")}
	})
}

// now is replaced by tests.
var now = time.Now

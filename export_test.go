package rup

import "ratna/api"

// RegisterNativeForTest adds a one-argument Go function that records text.
func RegisterNativeForTest(module, name string, f func(string)) {
	api.RegisterNative(module, name, func(c api.Caller, line int, args ...api.Object) api.Object {
		if len(args) == 1 {
			f(api.Display(args[0]))
		}
		return api.Nil
	})
}

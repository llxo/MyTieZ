//go:build !windows && !(darwin && !ios)

package sys

func SetWindowNoActivate(uintptr, bool) {}

func StartOutsideClickWatch(uintptr, func()) (func(), bool) { return func() {}, false }

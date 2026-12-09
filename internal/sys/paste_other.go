//go:build !windows && !(darwin && !ios)

package sys

func CancelGameModePaste() {}

func EnsurePastePermission() error { return nil }

func HasPastePermission() bool { return true }

func OpenAccessibilitySettings() error { return nil }

func SendPasteWith(method, text string, isTextKind bool) error {
	return nil
}

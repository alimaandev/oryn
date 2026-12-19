// Package assets embeds static resources (fonts, icons) into the Oryn binary.
package assets

import _ "embed"

// OrynIcon is the Windows icon used for Oryn windows.
//
//go:embed oryn.ico
var OrynIcon []byte

// Plus Jakarta Sans (SIL Open Font License 1.1) weights.
var (
	//go:embed fonts/PlusJakartaSans-Regular.ttf
	FontRegular []byte
	//go:embed fonts/PlusJakartaSans-Medium.ttf
	FontMedium []byte
	//go:embed fonts/PlusJakartaSans-SemiBold.ttf
	FontSemiBold []byte
	//go:embed fonts/PlusJakartaSans-Bold.ttf
	FontBold []byte
)

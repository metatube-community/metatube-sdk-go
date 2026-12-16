package imageutil

import (
	"bytes"
	"encoding/base64"
	"image/jpeg"
	"testing"

	"github.com/gen2brain/jpegn"
	"github.com/stretchr/testify/require"
)

// A JPEG with non-standard chroma subsampling (Y 2x2, Cb 1x1, Cr 2x2),
// which image/jpeg supports since Go 1.27.
const nonStandardSubsamplingJPEG = `
/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDAAwICQoJBwwKCgoNDQwOEh4TEhAQEiQaGxUeKyYtLComKSkv
NUQ6LzJAMykpO1E8QEZJTE1MLjlUWlNKWURLTEn/2wBDAQ0NDRIQEiMTEyNJMSkxSUlJSUlJSUlJSUlJ
SUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUn/wAARCAASACADASIAAhEBAyIB/8QA
GgAAAgMBAQAAAAAAAAAAAAAAAAUCBAYBA//EACkQAAIBAwMDAgcBAAAAAAAAAAECAwAEEQUSIRMxQRRh
BiIjUVKBseH/xAAYAQADAQEAAAAAAAAAAAAAAAAAAQIEA//EAB0RAAICAwADAAAAAAAAAAAAAAABAhED
ITEEIkH/2gAMAwEAAhEDEQA/AGGsXCarfRWF7K1ml2zTRosoJ3jAAyOM8HimGl65LqWjNbSBvU2shiea
UYDgZG4+c4xms2ksKSxajeosv0+mmB53ePcVo7Rrc2JezlV+sxk57nP3/lZnkZphjT0xrC70do11lLtn
lq3xBpq6UbeR0nYFC2xWK8MCeSBnsalZalpiXgdAgzIxBCgHBA/2rVqmmRSzborXqbs56YJ7e9TPobiQ
MERXXtvjA81am+szrx8qdtCyY57bR3nKb+i9qqzl1bQCOBRBGB0m42j8qWW0UaXjFY1U9Qdhiiis5Kb2
UgAv6SqjTWIUZM5ycd+BTBRh5scfJ4/dFFdlxCl1kPgAf//Z
`

// An RGB JPEG with non-standard subsampling (R 2x2, G 1x1, B 2x2),
// which image/jpeg does not support.
const unsupportedSubsamplingJPEG = `
/9j/7gAOQWRvYmUAZAAAAAAA/9sAQwAIBgYHBgUIBwcHCQkICgwUDQwLCwwZEhMPFB0aHx4dGhwcICQu
JyAiLCMcHCg3KSwwMTQ0NB8nOT04MjwuMzQy/8AAEQgAEgAgA1IiAEcRAEIiAP/EAB8AAAEFAQEBAQEB
AAAAAAAAAAABAgMEBQYHCAkKC//EALUQAAIBAwMCBAMFBQQEAAABfQECAwAEEQUSITFBBhNRYQcicRQy
gZGhCCNCscEVUtHwJDNicoIJChYXGBkaJSYnKCkqNDU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVmZ2hp
anN0dXZ3eHl6g4SFhoeIiYqSk5SVlpeYmZqio6Slpqeoqaqys7S1tre4ubrCw8TFxsfIycrS09TV1tfY
2drh4uPk5ebn6Onq8fLz9PX29/j5+v/aAAwDUgBHAEIAAD8A9L/4S7/pp+tH/CXf9NP1rwb/AIS7/pp+
tH/CXf8ATT9a+f68z/4RH/pn+lH/AAiP/TP9K95/4RH/AKZ/pR/wiP8A0z/Svef+Eu/6afrR/wAJd/00
/WvBv+Eu/wCmn60f8Jd/00/WivBv+ER/6Z/pR/wiP/TP9K95/wCER/6Z/pR/wiP/AEz/AEry/e/99vzo
3v8A32/OiiivUNif3F/KjYn9xfyooo3v/fb86N7/AN9vzoooo2J/cX8qNif3F/Kiiv/Z
`

func TestJPEGDecodeNonStandard(t *testing.T) {
	data, err := base64.StdEncoding.DecodeString(nonStandardSubsamplingJPEG)
	require.NoError(t, err)

	_, err = jpeg.Decode(bytes.NewReader(data))
	require.NoError(t, err)
}

func TestJPEGDecodeUnsupported(t *testing.T) {
	data, err := base64.StdEncoding.DecodeString(unsupportedSubsamplingJPEG)
	require.NoError(t, err)

	var jpegErr jpeg.UnsupportedError
	_, err = jpeg.Decode(bytes.NewReader(data))
	require.ErrorAs(t, err, &jpegErr)

	_, err = jpegn.Decode(bytes.NewReader(data))
	require.NoError(t, err)
}

func TestJPEGDecode(t *testing.T) {
	for _, test := range []struct {
		name, encoded string
	}{
		{name: "nonstandard", encoded: nonStandardSubsamplingJPEG},
		{name: "unsupported", encoded: unsupportedSubsamplingJPEG},
	} {
		t.Run(test.name, func(t *testing.T) {
			data, err := base64.StdEncoding.DecodeString(test.encoded)
			require.NoError(t, err)

			_, format, err := Decode(bytes.NewReader(data))
			require.NoError(t, err)
			require.Equal(t, "jpeg", format)
		})
	}
}

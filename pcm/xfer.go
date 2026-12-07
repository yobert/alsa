package pcm

import (
	"github.com/jancona/alsa/alsatype"
)

type XferI struct {
	Result alsatype.Sframes
	Buf    uintptr
	Frames alsatype.Uframes
}

const XferISize = 24

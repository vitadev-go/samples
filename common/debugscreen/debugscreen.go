//go:build vita

// Package debugscreen provides a Go text renderer for the Vita display.
package debugscreen

import (
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/display"
	"github.com/vitadev-go/vitasdk-go/vita/kernel/sysmem"
)

const (
	screenWidth       = 960
	screenHeight      = 544
	framePitch        = 960
	frameSize         = 2 * 1024 * 1024
	defaultFontScale  = 2
	defaultForeground = 0xffffffff
	defaultBackground = 0xff000000
)

var (
	frameName         = [20]byte{'t', 'i', 'n', 'y', 'g', 'o', '-', 'd', 'e', 'b', 'u', 'g', '-', 's', 'c', 'r', 'e', 'e', 'n', 0}
	frameID     int32 = -1
	framebuffer unsafe.Pointer
	cursorX     int
	cursorY     int
	fontScale          = defaultFontScale
	foreground  uint32 = defaultForeground
	background  uint32 = defaultBackground
	activeFont         = DefaultFont
)

// Init allocates a framebuffer and selects it for display.
func Init() int32 {
	if framebuffer != nil {
		return 0
	}
	frameID = sysmem.AllocMemBlock(&frameName[0], sysmem.MemBlockTypeUserCdramRW, frameSize, nil)
	if frameID < 0 {
		return frameID
	}
	if err := sysmem.GetMemBlockBase(frameID, &framebuffer); err < 0 {
		sysmem.FreeMemBlock(frameID)
		frameID = -1
		framebuffer = nil
		return err
	}
	clearFramebuffer()
	frame := display.FrameBuf{
		Size:        uint32(unsafe.Sizeof(display.FrameBuf{})),
		Base:        framebuffer,
		Pitch:       framePitch,
		PixelFormat: display.PixelFormatA8B8G8R8,
		Width:       screenWidth,
		Height:      screenHeight,
	}
	if err := display.SetFrameBuf(&frame, display.SetBufNextFrame); err < 0 {
		sysmem.FreeMemBlock(frameID)
		frameID = -1
		framebuffer = nil
		return err
	}
	cursorX = 0
	cursorY = 0
	fontScale = defaultFontScale
	foreground = defaultForeground
	background = defaultBackground
	activeFont = DefaultFont
	return 0
}

// Finish clears the selected framebuffer and releases its memory block.
func Finish() int32 {
	if framebuffer == nil {
		return 0
	}
	result := display.SetFrameBuf(nil, display.SetBufImmediate)
	freeResult := sysmem.FreeMemBlock(frameID)
	frameID = -1
	framebuffer = nil
	cursorX = 0
	cursorY = 0
	if result < 0 {
		return result
	}
	return freeResult
}

// SetFont selects an 8-bit glyph font and returns the active descriptor.
func SetFont(font *Font) *Font {
	if font != nil && font.Glyphs != nil && font.Width != 0 && font.Height != 0 && font.SizeW != 0 && font.SizeH != 0 {
		activeFont = *font
	}
	return &activeFont
}

// SetColors selects opaque RGB foreground and background colors.
func SetColors(fg, bg uint32) {
	foreground = 0xff000000 | fg&0x00ffffff
	background = 0xff000000 | bg&0x00ffffff
}

// SetScale changes the font scale from 1 through 4.
func SetScale(scale int) bool {
	if scale < 1 || scale > 4 {
		return false
	}
	fontScale = scale
	return true
}

// SetCursor moves the text cursor to pixel coordinates.
func SetCursor(x, y int) {
	if x < 0 {
		x = 0
	}
	if x >= screenWidth {
		x = screenWidth - 1
	}
	if y < 0 {
		y = 0
	}
	if y >= screenHeight {
		y = screenHeight - 1
	}
	cursorX = x
	cursorY = y
}

// Clear fills the screen with the current background color and resets the cursor.
func Clear() int32 {
	if framebuffer == nil {
		return -1
	}
	clearFramebuffer()
	cursorX = 0
	cursorY = 0
	return 0
}

// Print writes text to the display and returns the number of bytes drawn.
func Print(text string) int32 {
	if framebuffer == nil {
		return -1
	}
	var written int32
	for i := 0; i < len(text); i++ {
		ch := text[i]
		if ch == 0 {
			break
		}
		if writeByte(ch) {
			written++
		}
	}
	return written
}

// PrintBytes writes a NUL-terminated byte slice without converting it to a string.
func PrintBytes(text []byte) int32 {
	if framebuffer == nil {
		return -1
	}
	var written int32
	for _, ch := range text {
		if ch == 0 {
			break
		}
		if writeByte(ch) {
			written++
		}
	}
	return written
}

func writeByte(ch byte) bool {
	switch ch {
	case '\n':
		newline()
	case '\r':
		cursorX = 0
	default:
		drawCharacter(ch)
		return true
	}
	return false
}

// Println writes text followed by a newline.
func Println(text string) int32 {
	written := Print(text)
	if written < 0 {
		return written
	}
	Print("\n")
	return written
}

func clearFramebuffer() {
	pixels := unsafe.Slice((*uint32)(framebuffer), framePitch*screenHeight)
	for i := range pixels {
		pixels[i] = background
	}
}

func newline() {
	cursorX = 0
	cellHeight := int(activeFont.SizeH) * fontScale
	cursorY += cellHeight
	if cursorY+cellHeight > screenHeight {
		pixels := unsafe.Slice((*uint32)(framebuffer), framePitch*screenHeight)
		shift := cellHeight * framePitch
		for i := 0; i < len(pixels)-shift; i++ {
			pixels[i] = pixels[i+shift]
		}
		for i := len(pixels) - shift; i < len(pixels); i++ {
			pixels[i] = background
		}
		cursorY = screenHeight - cellHeight
	}
}

func drawCharacter(ch byte) {
	font := activeFont
	if ch < font.First || ch > font.Last {
		ch = '?'
	}
	width := int(font.Width)
	height := int(font.Height)
	cellWidth := int(font.SizeW) * fontScale
	cellHeight := int(font.SizeH) * fontScale
	if cursorX+cellWidth > screenWidth {
		newline()
	}
	if cursorY+cellHeight > screenHeight {
		newline()
	}
	glyphs := unsafe.Slice((*byte)(font.Glyphs), (int(font.Last)-int(font.First)+1)*((width+7)/8)*height)
	rowBytes := (width + 7) / 8
	glyphOffset := (int(ch) - int(font.First)) * rowBytes * height
	pixels := unsafe.Slice((*uint32)(framebuffer), framePitch*screenHeight)
	for y := 0; y < cellHeight; y++ {
		sourceY := y * height / cellHeight
		for x := 0; x < cellWidth; x++ {
			sourceX := x * width / cellWidth
			bits := glyphs[glyphOffset+sourceY*rowBytes+sourceX/8]
			color := background
			if bits&(1<<uint(7-sourceX%8)) != 0 {
				color = foreground
			}
			index := (cursorY+y)*framePitch + cursorX + x
			pixels[index] = color
		}
	}
	cursorX += cellWidth
}

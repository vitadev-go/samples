//go:build vita

package main

import (
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"github.com/vitadev-go/vitasdk-go/vita/kernel/modulemgr"
	"github.com/vitadev-go/vitasdk-samples/common/debugscreen"
)

func main() {
	if debugscreen.Init() < 0 {
		println("debug screen initialization failed")
		return
	}

	debugscreen.SetFont(&debugscreen.DefaultFont)
	debugscreen.Println("TinyGo Vita debug-screen showcase")
	debugscreen.Print("TinyGo version: ")
	debugscreen.Println(runtime.Version())
	var version modulemgr.SystemSwVersion
	version.Size = uint32(unsafe.Sizeof(version))
	if result := modulemgr.GetSystemSwVersion(&version); result < 0 {
		debugscreen.Println("Vita firmware: unavailable")
	} else {
		debugscreen.Print("Vita firmware: ")
		debugscreen.PrintBytes(version.VersionString[:])
		debugscreen.Println("")
	}

	debugscreen.Println("Text controls")
	debugscreen.Print("Before carriage return\r")
	debugscreen.Println("Carriage return replaces the line")

	debugscreen.SetColors(0xff4040, 0x003f00)
	debugscreen.Println("Red text on green background")
	debugscreen.SetColors(0xffffff, 0x00003f)
	debugscreen.Println("White text on blue background")
	debugscreen.SetColors(0xffffff, 0x000000)

	debugscreen.SetCursor(32, 240)
	debugscreen.Println("Text at pixel position 32, 240")

	smallFont := debugscreen.DefaultFont
	smallFont.SizeW = 5
	smallFont.SizeH = 6
	debugscreen.SetFont(&smallFont)
	debugscreen.SetScale(1)
	debugscreen.Println("Smaller font")
	debugscreen.SetFont(&debugscreen.DefaultFont)
	debugscreen.SetScale(2)
	debugscreen.Println("Default font restored")

	debugscreen.SetCursor(32, 330)
	debugscreen.Println("Foreground and background color samples")
	colors := [...]uint32{0x000000, 0x800000, 0x008000, 0x808000, 0x000080, 0x800080, 0x008080, 0xc0c0c0}
	for i, color := range colors {
		debugscreen.SetColors(0xffffff, color)
		debugscreen.Print(fmt.Sprintf(" %d ", i))
	}
	debugscreen.Println("")
	debugscreen.SetColors(0xffffff, 0x000000)

	for {
		time.Sleep(time.Second)
	}
}

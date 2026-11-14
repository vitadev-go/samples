//go:build vita

package main

import (
	"fmt"
	"os"
	"time"

	"github.com/vitadev-go/vitasdk-go/vita/ctrl"
	"github.com/vitadev-go/vitasdk-samples/common/debugscreen"
)

var buttons = [...]struct {
	mask  uint32
	label string
}{
	{ctrl.ButtonSelect, "SELECT"},
	{ctrl.ButtonStart, "START"},
	{ctrl.ButtonUp, "UP"},
	{ctrl.ButtonRight, "RIGHT"},
	{ctrl.ButtonDown, "DOWN"},
	{ctrl.ButtonLeft, "LEFT"},
	{ctrl.ButtonL2, "L2"},
	{ctrl.ButtonR2, "R2"},
	{ctrl.ButtonL1, "L1"},
	{ctrl.ButtonR1, "R1"},
	{ctrl.ButtonTriangle, "TRIANGLE"},
	{ctrl.ButtonCircle, "CIRCLE"},
	{ctrl.ButtonCross, "CROSS"},
	{ctrl.ButtonSquare, "SQUARE"},
}

func main() {
	if debugscreen.Init() < 0 {
		println("debug screen initialization failed")
		return
	}
	debugscreen.SetScale(1)
	debugscreen.Println("Vita controller input sample")
	debugscreen.Println("Hold SELECT + START + L2 + R2 to exit")

	if ctrl.SetSamplingMode(ctrl.ModeAnalog) < 0 {
		debugscreen.Println("controller sampling setup failed")
		for {
			time.Sleep(time.Second)
		}
	}

	var pad ctrl.Data
	var previous ctrl.Data
	first := true
	const exitButtons = ctrl.ButtonSelect | ctrl.ButtonStart | ctrl.ButtonL2 | ctrl.ButtonR2
	for {
		if ctrl.PeekBufferPositive(ctrl.PortDefault, &pad, 1) > 0 {
			if first || pad.Buttons != previous.Buttons || pad.LX != previous.LX || pad.LY != previous.LY || pad.RX != previous.RX || pad.RY != previous.RY {
				render(pad)
				previous = pad
				first = false
			}
			if pad.Buttons&exitButtons == exitButtons {
				debugscreen.Finish()
				os.Exit(0)
			}
		}
		time.Sleep(16 * time.Millisecond)
	}
}

func render(pad ctrl.Data) {
	debugscreen.Clear()
	debugscreen.Println("Vita controller input sample")
	debugscreen.Println("Hold SELECT + START + L2 + R2 to exit")
	debugscreen.Println(fmt.Sprintf("Buttons: %08X", pad.Buttons))
	debugscreen.Print("Pressed: ")
	pressed := false
	for _, button := range buttons {
		if pad.Buttons&button.mask != 0 {
			debugscreen.Print(button.label + " ")
			pressed = true
		}
	}
	if !pressed {
		debugscreen.Print("none")
	}
	debugscreen.Println("")
	debugscreen.Println(fmt.Sprintf("Left stick:  %3d %3d", pad.LX, pad.LY))
	debugscreen.Println(fmt.Sprintf("Right stick: %3d %3d", pad.RX, pad.RY))
}

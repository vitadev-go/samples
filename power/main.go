//go:build vita

package main

import (
	"fmt"
	"time"

	"github.com/vitadev-go/vitasdk-go/vita/ctrl"
	"github.com/vitadev-go/vitasdk-go/vita/power"
	"github.com/vitadev-go/vitasdk-samples/common/debugscreen"
)

func main() {
	if debugscreen.Init() < 0 {
		println("debug screen initialization failed")
		return
	}
	defer debugscreen.Finish()
	if result := ctrl.SetSamplingMode(ctrl.ModeAnalog); result < 0 {
		debugscreen.Println(fmt.Sprintf("Controller setup failed: %d", result))
		return
	}

	var pad ctrl.Data
	for {
		debugscreen.Clear()
		debugscreen.Println("TinyGo Vita power sample")
		debugscreen.Println("Press START to exit")
		debugscreen.Println(fmt.Sprintf("External power: %s", yesNo(power.IsPowerOnline())))
		debugscreen.Println(fmt.Sprintf("Low battery:    %s", yesNo(power.IsLowBattery())))
		debugscreen.Println(fmt.Sprintf("Charging:       %s", yesNo(power.IsBatteryCharging())))
		debugscreen.Println(fmt.Sprintf("Battery:        %d%%", power.GetBatteryLifePercent()))
		life := power.GetBatteryLifeTime()
		debugscreen.Println(fmt.Sprintf("Remaining:      %02dh %02dm", life/60, life%60))
		debugscreen.Println(fmt.Sprintf("Battery temp:   %d C", power.GetBatteryTemp()))
		debugscreen.Println(fmt.Sprintf("Battery voltage:%d mV", power.GetBatteryVolt()))
		debugscreen.Println(fmt.Sprintf("ARM / BUS / GPU:%d / %d / %d MHz", power.GetArmClockFrequency(), power.GetBusClockFrequency(), power.GetGpuClockFrequency()))

		if ctrl.PeekBufferPositive(ctrl.PortDefault, &pad, 1) > 0 && pad.Buttons&ctrl.ButtonStart != 0 {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}

func yesNo(value int32) string {
	if value > 0 {
		return "yes"
	}
	return "no"
}

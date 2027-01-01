//go:build vita

package main

import (
	"fmt"
	"time"

	"github.com/vitadev-go/vitasdk-go/vita/touch"
	"github.com/vitadev-go/vitasdk-samples/common/debugscreen"
)

func main() {
	if debugscreen.Init() < 0 {
		println("debug screen initialization failed")
		return
	}
	defer debugscreen.Finish()
	for port := touch.PortFront; port < touch.PortMaxNum; port++ {
		if result := touch.SetSamplingState(uint32(port), touch.SamplingStateStart); result < 0 {
			debugscreen.Println(fmt.Sprintf("Touch setup failed: %d", result))
			return
		}
		if result := touch.EnableTouchForce(uint32(port)); result < 0 {
			debugscreen.Println(fmt.Sprintf("Touch force setup failed: %d", result))
			return
		}
	}
	defer func() {
		for port := touch.PortFront; port < touch.PortMaxNum; port++ {
			touch.DisableTouchForce(uint32(port))
			touch.SetSamplingState(uint32(port), touch.SamplingStateStop)
		}
	}()

	debugscreen.Println("TinyGo Vita touch sample")
	debugscreen.Println("Swipe one finger to the bottom to exit")
	var previous, current [2]touch.Data
	for {
		previous = current
		debugscreen.Clear()
		debugscreen.Println("TinyGo Vita touch sample")
		debugscreen.Println("Swipe one finger down to exit")
		for port := touch.PortFront; port < touch.PortMaxNum; port++ {
			i := int(port)
			if touch.Peek(uint32(port), &current[i], 1) < 0 {
				continue
			}
			name := "FRONT"
			if port == touch.PortBack {
				name = "BACK"
			}
			debugscreen.Println(fmt.Sprintf("%s contacts: %d", name, current[i].ReportNum))
			count := int(current[i].ReportNum)
			if count > len(current[i].Report) {
				count = len(current[i].Report)
			}
			for report := 0; report < count; report++ {
				point := current[i].Report[report]
				debugscreen.Println(fmt.Sprintf("  #%d x:%4d y:%4d force:%3d", point.ID, point.X, point.Y, point.Force))
			}
		}

		front := int(touch.PortFront)
		if current[front].ReportNum == 1 && previous[front].ReportNum == 1 &&
			current[front].Report[0].Y >= 1000 && previous[front].Report[0].Y < 1000 {
			return
		}
		time.Sleep(16 * time.Millisecond)
	}
}

//go:build vita

package main

import (
	"fmt"
	"time"

	"github.com/vitadev-go/vitasdk-go/vita/rtc"
	"github.com/vitadev-go/vitasdk-samples/common/debugscreen"
)

func main() {
	if debugscreen.Init() < 0 {
		println("debug screen initialization failed")
		return
	}
	defer debugscreen.Finish()

	debugscreen.Println("TinyGo Vita RTC sample")
	var phoenix, local rtc.DateTime
	if result := rtc.GetCurrentClock(&phoenix, 13); result < 0 {
		debugscreen.Print("RTC clock error: ")
		debugscreen.Println(fmt.Sprint(result))
		return
	}
	if result := rtc.GetCurrentClockLocalTime(&local); result < 0 {
		debugscreen.Print("Local clock error: ")
		debugscreen.Println(fmt.Sprint(result))
		return
	}
	debugscreen.Println(fmt.Sprintf("Phoenix Island: %04d/%02d/%02d %02d:%02d:%02d.%06d", phoenix.Year, phoenix.Month, phoenix.Day, phoenix.Hour, phoenix.Minute, phoenix.Second, phoenix.Microsecond))
	debugscreen.Println(fmt.Sprintf("Local time:     %04d/%02d/%02d %02d:%02d:%02d.%06d", local.Year, local.Month, local.Day, local.Hour, local.Minute, local.Second, local.Microsecond))
	debugscreen.Println(fmt.Sprintf("Valid date: %d", rtc.CheckValid(&local)))
	debugscreen.Println(fmt.Sprintf("Weekday: %d (Sunday is 0)", rtc.GetDayOfWeek(int32(local.Year), int32(local.Month), int32(local.Day))))
	debugscreen.Println(fmt.Sprintf("Days this month: %d", rtc.GetDaysInMonth(int32(local.Year), int32(local.Month))))
	debugscreen.Println(fmt.Sprintf("Leap year: %d", rtc.IsLeapYear(int32(local.Year))))
	debugscreen.Println(fmt.Sprintf("Tick resolution: %d", rtc.GetTickResolution()))

	var current, advanced rtc.Tick
	if rtc.GetCurrentTick(&current) == 0 {
		debugscreen.Println(fmt.Sprintf("Current tick: %d", current.Value))
		if rtc.TickAddSeconds(&advanced, &current, 120) == 0 {
			debugscreen.Println(fmt.Sprintf("Tick + 120 sec: %d", advanced.Value))
		}
		var formatted [64]byte
		if rtc.FormatRFC3339(&formatted[0], &current, 0) == 0 {
			debugscreen.Print("RFC3339 UTC: ")
			debugscreen.PrintBytes(formatted[:])
			debugscreen.Println("")
		}
	}

	date := []byte("2002-10-02T10:00:00-05:00\x00")
	var parsed rtc.Tick
	if rtc.ParseRFC3339(&parsed, &date[0]) == 0 {
		debugscreen.Println(fmt.Sprintf("Parsed RFC3339 tick: %d", parsed.Value))
	}

	debugscreen.Println("Closes in 60 seconds")
	for remaining := 60; remaining > 0; remaining-- {
		debugscreen.SetCursor(0, 512)
		debugscreen.Print(fmt.Sprintf("Closing in %2d seconds", remaining))
		time.Sleep(time.Second)
	}
}

//go:build vita

package main

import (
	"io"
	"net"
	"runtime"
	"unsafe"

	vitanet "github.com/vitadev-go/vitasdk-go/vita/net"
	"github.com/vitadev-go/vitasdk-go/vita/net/netctl"
	"github.com/vitadev-go/vitasdk-go/vita/sysmodule"
	"github.com/vitadev-go/vitasdk-samples/common/debugscreen"
)

var networkMemory [1<<20 + 4095]byte

func initNetworking() bool {
	if sysmodule.LoadModule(sysmodule.ModuleNet) < 0 {
		debugscreen.Println("Could not load SceNet")
		return false
	}
	base := (uintptr(unsafe.Pointer(&networkMemory[0])) + 4095) &^ uintptr(4095)
	param := vitanet.InitParam{Memory: unsafe.Pointer(base), Size: 1 << 20}
	if result := vitanet.Init(&param); result < 0 {
		debugscreen.Println("sceNetInit failed")
		return false
	}
	if netctl.Init() < 0 {
		debugscreen.Println("sceNetCtlInit failed")
		return false
	}
	var state int32
	if netctl.InetGetState(&state) < 0 || state != netctl.StateConnected {
		debugscreen.Println("Connect Vita to Wi-Fi first")
		return false
	}
	return true
}

func main() {
	if debugscreen.Init() < 0 {
		println("debug screen initialization failed")
		return
	}
	debugscreen.Println("TinyGo Vita TCP/HTTP sample")
	debugscreen.Print("TinyGo version: ")
	debugscreen.Println(runtime.Version())

	if initNetworking() {
		debugscreen.Println("Connecting to example.com:80")
		conn, err := net.Dial("tcp", "example.com:80")
		if err != nil {
			debugscreen.Print("DNS lookup failed: ")
			debugscreen.Println(err.Error())
			debugscreen.Println("Trying direct example.com IPv4")
			conn, err = net.Dial("tcp", "93.184.216.34:80")
		}
		if err != nil {
			debugscreen.Print("Connect failed: ")
			debugscreen.Println(err.Error())
		} else {
			_, err = io.WriteString(conn, "GET / HTTP/1.1\r\nHost: example.com\r\nConnection: close\r\n\r\n")
			if err != nil {
				debugscreen.Print("Request failed: ")
				debugscreen.Println(err.Error())
			} else {
				debugscreen.Println("Response:")
				var response [512]byte
				n, readErr := conn.Read(response[:])
				if n > 0 {
					debugscreen.Println(string(response[:n]))
				}
				if readErr != nil && readErr != io.EOF {
					debugscreen.Print("Read failed: ")
					debugscreen.Println(readErr.Error())
				}
			}
			conn.Close()
		}
	}

	for {
	}
}

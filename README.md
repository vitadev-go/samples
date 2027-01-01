# Vita Go samples

TinyGo samples for the PlayStation Vita. The shared `common/debugscreen`
package draws text directly in Go and stores its font as Go data. It does not
link VitaSDK's C debug-screen helper.

The font data is based on [VitaSDK's `debugScreenFont.c`](https://github.com/vitasdk/samples/blob/master/common/debugScreenFont.c).

Use TinyGo with the Vita target, VitaSDK tools, and `vitago` on `PATH`:

```sh
export VITASDK=/usr/local/vitasdk
export PATH="$VITASDK/bin:$PATH"
```

Build `vitago` from the `vitago` checkout with `go build -o vitago .`, then put
that binary on `PATH`.

## Debug-screen showcase

The sample demonstrates text output, colors, cursor positioning, and font
sizing. From the `debugscreen` directory, run:

```sh
vitago doctor
vitago build -v
```

The VPK and intermediate ELF, VELF, `eboot.bin`, and `param.sfo` files are
written to `build/vitago`.

## Controller input

The controller sample displays the button mask, pressed button names, and
analog stick positions. Hold Select, Start, L2, and R2 together to exit. From
the `ctrl` directory, run:

```sh
vitago doctor
vitago build -v
```

Its VPK and intermediate files are written to `build/vitago`. Each sample's
`vitago.json` lists its VitaSDK stub libraries. `vitago` discovers the
exported symbols from those libraries.

## HTTP client

The `net` sample initializes SceNet and SceNetCtl, checks that the Vita is
connected, then uses TinyGo's `net/http` client to fetch `http://example.com/`.
It displays the status and the first part of the response on the debug screen.
From the `net` directory, run:

```sh
vitago doctor
vitago build -v
```

The generated VPK and intermediate files are written to `build/vitago`. This
sample uses plain HTTP; TinyGo's Vita netdev does not support TLS yet.

## RTC

The RTC sample shows the local clock and a selected time zone, validates the
current date, prints calendar details, exercises RTC ticks, and formats and
parses an RFC3339 timestamp. It exits after 60 seconds. From the `rtc`
directory, run:

```sh
vitago doctor
vitago build -v
```

## Power

The power sample displays external power, battery state, remaining time,
temperature, voltage, and CPU, bus, and GPU clock frequencies. Press Start to
exit. From the `power` directory, run:

```sh
vitago doctor
vitago build -v
```

## Touch

The touch sample displays contact coordinates and force for the front and back
touch surfaces. Swipe one finger down on the front surface to exit. From the
`touch` directory, run:

```sh
vitago doctor
vitago build -v
```

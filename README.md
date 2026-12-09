<p align="center">
  <img src="docs/banner.png" alt="mHOTAS: your phone as a flight stick for Microsoft Flight Simulator 2024">
</p>

# mHOTAS (Mobile Hands On Throttle And Stick)

[![Go](https://github.com/Cris10Lobo/mhotas/actions/workflows/go.yml/badge.svg)](https://github.com/Cris10Lobo/mhotas/actions/workflows/go.yml)
[![Flutter](https://github.com/Cris10Lobo/mhotas/actions/workflows/flutter.yml/badge.svg)](https://github.com/Cris10Lobo/mhotas/actions/workflows/flutter.yml)

mHOTAS turns your phone into a flight control for Microsoft Flight Simulator 2024. Tilt the phone to
fly pitch and roll, use the on-screen levers for throttle and rudder, and tap buttons for gear, flaps,
spoilers, trim and brakes. The phone also shows what the aircraft is doing, so if you move the flaps
with your mouse in the sim, the app's flap indicator follows.

Most phone joystick apps push input through a virtual joystick driver and can't read anything back.
mHOTAS also uses a virtual joystick (vJoy) for input by default, but it stays connected to the sim
through [SimConnect](https://docs.flightsimulator.com/msfs2024/html/6_Programming_APIs/SimConnect/SimConnect_API_Reference.htm)
and streams flaps, gear, throttle, spoilers, trim, parking brake, pause, autopilot and autothrottle
state back to the phone.

This is an alpha. Expect rough edges, and please open an issue when something breaks.

## Features

### Tilt to fly
Pitch and roll come from the phone's motion sensors. Tap Calibrate to set neutral however you're holding it, or switch to an on-screen stick.

### The whole cockpit in your hands
Throttle with reverse, rudder, flaps, gear, speedbrake, trim, parking and toe brakes, autopilot disconnect and pause.

### Stays in sync with the sim
Flaps, gear, throttle, spoilers, trim, brakes, autopilot and autothrottle stream back from MSFS. Change something with your mouse and the app follows.

### Feel the aircraft
The phone vibrates with the stall warning and rumbles while you taxi.

### Your layout
Drag any control to where your thumbs want it. The layout is saved.

### Safe when Wi-Fi drops
Pitch, roll and rudder return to neutral within half a second, and the throttle stays put.

### Two ways to send input
Use vJoy, a virtual joystick you bind in MSFS's controls menu like any other device, or send everything straight through SimConnect with nothing extra to install.

## The flying screen

<p align="center">
  <img src="docs/screen.png" alt="The mHOTAS flying screen" width="720">
</p>

| Control | What it does |
|---------|--------------|
| Tilt the phone | Pitch and roll. The attitude display in the middle shows what the sim gets. |
| Pause button on the attitude display | Holds pitch and roll at neutral so you can put the phone down. Everything else keeps working. |
| Calibrate | Sets how you're holding the phone right now as neutral. |
| Throttle (THR) | Drag up for power. Below the idle line is reverse thrust, if "Reverse thrust on the axis" is on. Shows A/T while autothrottle is flying. |
| Rudder | Drag left or right. Springs back to center when you let go. |
| Trim ▲ ▼ | Elevator trim. Hold to keep trimming. The percentage is the sim's trim position. |
| AP (AP DISC) | Disconnects the autopilot. Lit while the autopilot is on. |
| Speedbrake (SPD) | Drag to deploy, from 0 (retracted) to 1 (full). The lever stays where you leave it; the small tick beside it is where the sim's handle actually is. ARM toggles auto spoilers. |
| Flaps (FLAP) | Drag to the notch you want. Follows the sim if you move flaps there. |
| Gear | Tap to raise or lower. Shows UP, DOWN or in transit. |
| Park brake (P) | Tap to toggle the parking brake. |
| Toe brake (BRK) | Hold to brake. |
| Pause (top bar) | Pauses the sim. |
| Move icon (top bar) | Edit mode: drag controls around, then tap again to lock the layout. |
| Settings | On-screen stick instead of tilt, +/- throttle buttons instead of the lever, throttle options and per-axis calibration. |

## Planned

- Microsoft Flight Simulator 2020 support
- X-Plane support

## What you need

- A Windows PC running MSFS 2024.
- An Android phone, or an iPhone plus a Mac with Xcode (see below).
- The phone and the PC on the same Wi-Fi network.
- [vJoy](https://github.com/BrunnerInnovation/vJoy/releases) installed on the PC (for the default input mode).

## Install

### 1. Download

Grab the latest files from the [Releases page](https://github.com/Cris10Lobo/mhotas/releases):

- `mhotas-<version>.apk` for your Android phone
- `mhotas-setup-<version>.exe` for your PC (or `mhotas-server-<version>-windows.zip` if you'd rather
  run the command-line server, see [Command-line server](#command-line-server))

### 2. Install the app on Android

1. Copy the APK to your phone, or download it straight from the Releases page on the phone.
2. Open it. Android will ask you to allow installs from that source (your browser or file manager). Allow it.
3. Tap Install.

Alpha builds aren't signed with a stable key yet, so to update you may need to uninstall the old
version first.

### 2b. Install the app on iPhone

There's no iOS download, because Apple doesn't allow sideloading an app file the way Android does. You
can build it yourself on a Mac:

1. Install [Flutter](https://docs.flutter.dev/get-started/install) and Xcode.
2. Clone this repo, then run `cd app && flutter pub get`.
3. Open `app/ios/Runner.xcworkspace` in Xcode, pick your Apple ID under Signing & Capabilities, and
   change the bundle identifier to something unique to you.
4. Plug in your iPhone and run `flutter run --release`.

With a free Apple ID the app stops launching after 7 days and you'll have to run it again from Xcode.

### 3. Set up vJoy

1. Install vJoy and open Configure vJoy.
2. On device 1, enable the axes X, Y, Z, Rx and Rz, set the number of buttons to 15, and click Apply.

Skip this if you'll use the SimConnect input mode (see [SimConnect input mode](#simconnect-input-mode)).

### 4. Install mHOTAS on the PC

1. Run `mhotas-setup-<version>.exe`. The installer isn't code-signed yet, so Windows SmartScreen may
   warn about an unknown publisher: click More info, then Run anyway.
2. Choose whether mHOTAS starts with Windows, with MSFS 2024, or both (both are selected by default).
   It runs in the system tray. These take effect the first time you open mHOTAS, and you can change
   them later in Settings.
3. Open mHOTAS. Setup asks for the input mode (vJoy or SimConnect), shows the vJoy bindings, and then
   shows the QR code for the phone.

The installer includes `SimConnect.dll`, so you don't need the MSFS SDK, and it allows mHOTAS through
Windows Firewall. Closing the window keeps mHOTAS running in the tray; right-click the tray icon to quit.
Your settings and the log are in `%APPDATA%\mhotas` (Settings, Open config folder). Uninstalling
keeps them, so a reinstall picks up your calibration; delete that folder to start fresh.

### 5. Connect the phone

Open mHOTAS on the phone and tap Scan QR code, then point the camera at the QR code in the mHOTAS
window. If scanning doesn't work, type the IP address and port shown under the QR code instead.

Hold the phone the way you want to fly and tap Calibrate at the top of the screen to set that as neutral.

### 6. Bind the controls in MSFS

In MSFS, go to Controls, select vJoy Device, and bind each input. The mHOTAS window shows this table
too (Settings, vJoy bindings).

| vJoy | Control | MSFS binding |
|------|---------|--------------|
| Y | pitch | Elevator axis |
| X | roll | Ailerons axis |
| Z | throttle | Throttle axis (`-100 to 100%` if "Reverse thrust on the axis" is on, otherwise `0 to 100%`) |
| Rz | rudder | Rudder axis |
| Rx | speedbrake | Spoilers axis |
| 1 | gear | Toggle landing gear |
| 2 | parking brake | Toggle parking brake |
| 3 | pause | Toggle pause |
| 4 / 5 | flaps up / down | Increase / decrease flaps |
| 6 | toe brake | Brakes (hold) |
| 7 / 8 | unused (were spoilers up / down) | |
| 9 | spoiler arm | Toggle arm spoilers |
| 10 | autopilot disconnect | Autopilot off |
| 11 / 12 | trim up / down | Elevator trim up / down |
| 13 / 14 | throttle up / down | Increase / decrease throttle |
| 15 | reverse thrust | Reverse thrust (hold) |

If pitch or roll goes the wrong way, tick "reverse axis" on that binding in MSFS. For the throttle,
use Settings, Throttle, Invert in the app instead. If the speedbrake deploys when the lever is retracted,
turn on Settings, Speedbrake, Reverse speedbrake. Buttons 13 to 15 are only needed for the throttle buttons.

You only have to do this once. MSFS saves the bindings in a profile.

## Settings worth knowing

- Reverse thrust on the axis (Settings, Throttle): use this for aircraft that have reverse below idle on the
  same lever. You then also set where idle sits. On airliners with an idle detent it's well below the
  middle of the axis, so adjust it until the phone's idle puts the sim's lever exactly at idle.
- Autothrottle: while it's on, the throttle lever shows an A/T badge and the server stops moving the
  vJoy throttle to match the sim, so it doesn't knock autothrottle off.
- Calibration (Settings, Calibration): dead zone, response curve (expo), invert and smoothing for each
  axis. Changes apply right away and the server saves them to its `config.json` (`%APPDATA%\mhotas` for
  the installed app, next to the exe for the command-line server).
- Reverse speedbrake (Settings, Speedbrake): turn on if the sim deploys when the phone's lever is
  retracted, instead of changing the binding in MSFS.
- Aircraft profiles (`aircraft` in `config.json`): some aircraft, like the FlyByWire A32NX, keep their
  throttle lever, autopilot, autothrust, parking brake, spoiler and flap state in their own variables, so the phone would show the wrong state.
  A profile tells the server which variable to read for an aircraft whose title contains a given text.
  The A32NX one is built in; the server logs the loaded aircraft's title and which profile it picked.

## SimConnect input mode

Instead of vJoy, the server can send every control as a SimConnect event. Pick SimConnect during
setup or under Input in the mHOTAS window (command-line server: pick `simconnect` when it asks, or add
`--input=simconnect` to `start-mhotas.bat`). You don't need vJoy or any MSFS
bindings in this mode. The two modes never mix: if vJoy
is selected and isn't set up right, the server stops and tells you what's missing instead of switching
modes on its own.

## Command-line server

The release zip has the same server without a window, for people who prefer a terminal:

1. Unzip `mhotas-server-<version>-windows.zip` anywhere and keep the files together (it includes
   `SimConnect.dll`).
2. Double-click `start-mhotas.bat`. The first time, Windows Firewall asks whether to allow
   mhotas-server on the network: allow it on private networks, or the phone can't reach it.
3. Pick the input mode (Enter for vJoy). The terminal shows the QR code, status and log.

Don't run it and the installed app at the same time: both listen on port 9750.

## Troubleshooting

- The app says it's connecting and never connects: make sure the phone and PC are on the same network
  and that Windows Firewall allows mHOTAS (the installer adds the rule; the command-line server asks
  the first time). The installer's rule only allows the local network on Private networks, so if
  Windows has your Wi-Fi set to Public, change it to Private (Settings, Network & internet, Wi-Fi,
  your network). Guest Wi-Fi networks often block devices from talking to each other.
- mHOTAS says a vJoy axis or button is missing: open Configure vJoy and check device 1 has
  X, Y, Z, Rx, Rz and 15 buttons.
- Controls do nothing in the sim: check the bindings in MSFS are on the vJoy Device, not your keyboard
  or another controller profile.
- The server logs an error about SimConnect.dll: `SimConnect.dll` has to be in the same folder as
  the exe. Reinstall, or unzip the release again, if it went missing.
- The server stays on "Connecting" for SimConnect: MSFS has to be running. The server keeps retrying,
  so you can start it before or after the sim.
- If the phone loses connection mid-flight, pitch, roll and rudder go back to neutral after about half
  a second and the throttle stays where it was.

## Development

The repo has three parts:

- `server/`: the Go server for the PC. It talks to SimConnect and vJoy and listens for the phone over UDP.
  `server/cli` is the command-line server, `server/desktop` the installable tray app, and both share
  the packages in `server/internal`.
- `app/`: the Flutter app for Android and iOS.
- `tools/udp-fake-phone/`: sends fake phone packets so you can test the server without a phone or MSFS.

The UDP protocol between the app and the server is described in [docs/protocol.md](docs/protocol.md).

You need Go 1.26 or newer and the Flutter SDK. The server only talks to the sim on Windows, but it
builds anywhere, and the `log` backend runs without MSFS:

```sh
cd server
go run ./cli --backend=log

# in another terminal
cd tools/udp-fake-phone
go run . --target=127.0.0.1:9750
```

For the app, use a real phone, since emulators don't have useful motion sensors:

```sh
cd app
flutter pub get
flutter test
flutter run
```

To run your own build against the sim you need `SimConnect.dll`. If the `SIMCONNECT_DLL`
environment variable is set, the server uses that path. Otherwise it looks next to `mhotas-server.exe`,
then in the usual MSFS 2024 SDK install folders. Installing the SDK from Developer Mode
in MSFS is the simplest way to get it.

`make desktop` builds the tray app and runs it from WSL (the desktop app is Windows-only; it uses Wails,
which needs no C compiler for Windows builds).

Pushing a tag like `v0.1.0-alpha.1` builds the APK, the Windows installer and the command-line server
zip and attaches them to a GitHub release. `SimConnect.dll` isn't in this repo. The release workflow downloads the newest MSFS
2024 SDK installer from Microsoft, pulls the DLL out of it and puts it in the server zip and the installer. The release
notes say which SDK version it came from.

## License

MIT

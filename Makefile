.PHONY: server desktop fake-phone probe

# Built as Windows .exe files and run through WSL2 interop so they get real
# DLL access (SimConnect, vJoy). Use INPUT=vjoy|simconnect to skip the TUI picker.
server:
	cd server/cli && GOOS=windows GOARCH=amd64 go build -o mhotas-server.exe . && ./mhotas-server.exe --backend=simconnect --config=../config.json $(if $(INPUT),--input=$(INPUT))

# The installable tray app, run straight from the build folder (it seeds
# %APPDATA%\mhotas\config.json from server/config.json on first run).
desktop:
	cd server && GOOS=windows GOARCH=amd64 go build -ldflags=-H=windowsgui -o desktop/mhotas.exe ./desktop && cp config.json desktop/ && ./desktop/mhotas.exe

# A Linux process would sit in a different network namespace than the
# Windows server, and WSL2 UDP loopback forwarding is unreliable.
fake-phone:
	cd tools/udp-fake-phone && GOOS=windows GOARCH=amd64 go build -o udp-fake-phone.exe . && ./udp-fake-phone.exe --target=127.0.0.1:9750

# Reads sim vars from the running sim, e.g.
# make probe VARS='"SPOILERS HANDLE POSITION,percent" L:A32NX_SPOILERS_HANDLE_POSITION'
probe:
	cd server/cmd/simprobe && GOOS=windows GOARCH=amd64 go build -o simprobe.exe . && ./simprobe.exe $(VARS)

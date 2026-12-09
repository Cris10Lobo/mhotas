package tui

import (
	"fmt"

	"github.com/skip2/go-qrcode"
)

// connectQR renders addr ("ip:port") as a terminal QR code. Medium error
// correction keeps the terminal footprint small.
func connectQR(addr string) (qr string, err error) {
	code, err := qrcode.New(addr, qrcode.Medium)
	if err != nil {
		return "", fmt.Errorf("tui: generating QR code: %w", err)
	}
	return code.ToSmallString(false), nil
}

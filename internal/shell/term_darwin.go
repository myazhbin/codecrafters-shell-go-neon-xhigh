//go:build darwin

package shell

import (
	"syscall"
	"unsafe"
)

type termState struct {
	termios syscall.Termios
}

func isTerminal(fd uintptr) bool {
	var t syscall.Termios
	_, _, errno := syscall.Syscall6(
		syscall.SYS_IOCTL,
		fd,
		uintptr(syscall.TIOCGETA),
		uintptr(unsafe.Pointer(&t)),
		0, 0, 0,
	)
	return errno == 0
}

func enableRawMode(fd uintptr) (*termState, error) {
	var orig syscall.Termios
	_, _, errno := syscall.Syscall6(
		syscall.SYS_IOCTL,
		fd,
		uintptr(syscall.TIOCGETA),
		uintptr(unsafe.Pointer(&orig)),
		0, 0, 0,
	)
	if errno != 0 {
		return nil, errno
	}

	raw := orig
	raw.Lflag &^= syscall.ICANON | syscall.ECHO
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0

	_, _, errno = syscall.Syscall6(
		syscall.SYS_IOCTL,
		fd,
		uintptr(syscall.TIOCSETA),
		uintptr(unsafe.Pointer(&raw)),
		0, 0, 0,
	)
	if errno != 0 {
		return nil, errno
	}

	return &termState{termios: orig}, nil
}

func restoreTermMode(fd uintptr, state *termState) error {
	if state == nil {
		return nil
	}
	_, _, errno := syscall.Syscall6(
		syscall.SYS_IOCTL,
		fd,
		uintptr(syscall.TIOCSETA),
		uintptr(unsafe.Pointer(&state.termios)),
		0, 0, 0,
	)
	if errno != 0 {
		return errno
	}
	return nil
}

package platform

import (
	"fmt"
)

// OS is a supported operating system.
type OS int

const (
	Linux OS = iota
	Android
	MacOS
	Windows
	UnknownOS
)

func (o OS) String() string {
	switch o {
	case Linux:
		return "linux"
	case Android:
		return "android"
	case MacOS:
		return "macos"
	case Windows:
		return "windows"
	default:
		return "unknown"
	}
}

// GOOS is the GOOS value for the go toolchain.
func (o OS) GOOS() string {
	switch o {
	case MacOS:
		return "darwin"
	default:
		return o.String()
	}
}

// Arch is a supported CPU architecture.
type Arch int

const (
	ARM64 Arch = iota
	ARM32
	AMD64
	AMD32
	UnknownArch
)

func (a Arch) String() string {
	switch a {
	case ARM64:
		return "arm64"
	case ARM32:
		return "arm32"
	case AMD64:
		return "amd64"
	case AMD32:
		return "amd32"
	default:
		return "unknown"
	}
}

// GOARCH is the GOARCH value for the go toolchain.
func (a Arch) GOARCH() string {
	switch a {
	case ARM32:
		return "arm"
	case AMD32:
		return "386"
	default:
		return a.String()
	}
}

// Info is a build target.
type Info struct {
	OS   OS
	Arch Arch
}

func (i Info) String() string {
	return fmt.Sprintf("%s-%s", i.OS.String(), i.Arch.String())
}

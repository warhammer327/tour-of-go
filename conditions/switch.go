package conditions

import "runtime"

func UseSwitch() string {
	switch os := runtime.GOOS; os {
	case "darwin":
		return "mac"
	case "linux":
		return "linux"
	default:
		return os
	}
}

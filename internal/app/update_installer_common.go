package app

import goruntime "runtime"

func goArchitecture() string {
	switch goruntime.GOARCH {
	case "arm64":
		return "arm64"
	default:
		return "amd64"
	}
}

// Package main provides the entry point for the container-notification-bridge application.
// It acts as a proxy that enables containers to send notifications to the host machine by
// bridging the D-Bus notification interface between the container's environment and the host.
package main

import (
	"fmt"
	"os"

	"github.com/LucasAVasco/container-notification-bridge/backend/container"
	"github.com/LucasAVasco/container-notification-bridge/backend/host"
)

func main() {
	err := run()
	if err != nil {
		panic(err)
	}
}

func run() error {
	if len(os.Args) < 2 {
		return fmt.Errorf("invalid arguments, must be 'host' or 'container'")
	}

	switch os.Args[1] {
	case "host":
		return host.RunService()
	case "container":
		return container.RunService()
	default:
		return fmt.Errorf("invalid argument: %s", os.Args[1])
	}
}

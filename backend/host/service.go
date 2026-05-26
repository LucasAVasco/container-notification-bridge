// Package host implements the host-side service of the notification bridge.
// It listens for incoming connections from containers via a Unix domain socket,
// forwards notification requests to the host's D-Bus Session Bus, and relays
// responses and signals back to the connected containers.
package host

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/LucasAVasco/container-notification-bridge/bridge"
	"github.com/LucasAVasco/container-notification-bridge/freedesktop"
	"github.com/LucasAVasco/container-notification-bridge/variant"
	"github.com/LucasAVasco/container-notification-bridge/writer"
	"github.com/godbus/dbus/v5"
)

// RunService initializes and starts the host-side notification bridge service.
// It sets up the Unix domain socket listener, connects to the system D-Bus Session Bus,
// and enters a loop to accept and handle incoming container connections.
func RunService() error {
	socketPath := bridge.GetSocketPath()

	// Cleanup if exists
	if _, err := os.Stat(socketPath); err == nil {
		// Check if there is a process using the socket
		thereIsProcess, err := isThereProcessUsingSocket(socketPath)
		if err != nil {
			return fmt.Errorf("failed to check if there is a process using the socket: %w", err)
		}
		if thereIsProcess {
			return fmt.Errorf("there is a process using the socket: %s", socketPath)
		}

		// Delete the socket, so it can be recreated
		err = os.Remove(socketPath)
		if err != nil {
			return fmt.Errorf("can not remove socket file: %w", err)
		}
	}

	// Ensure top directory exists
	topDir := filepath.Dir(socketPath)
	err := os.MkdirAll(topDir, 0700)
	if err != nil {
		return fmt.Errorf("can not create top directory: %w", err)
	}

	// Open the listener
	listener, err := bridge.NewListener(socketPath)
	if err != nil {
		return fmt.Errorf("failed to open notification bridge listener: %w", err)
	}

	// Connect to the D-Bus Session Bus
	dbusConn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("failed to connect to D-Bus: %w", err)
	}
	defer dbusConn.Close()

	// Configure D-Bus to receive notifications
	err = dbusConn.AddMatchSignal(
		dbus.WithMatchInterface(freedesktop.DbusInterface),
		dbus.WithMatchObjectPath(freedesktop.DbusObjectPath),
	)
	if err != nil {
		return fmt.Errorf("Error adding match rule: %w", err)
	}

	for {
		bridgeConn, err := listener.Accept()
		if err != nil {
			return fmt.Errorf("failed to accept connection: %w", err)
		}
		log.Println("Accepted new connection")

		go func() {
			defer bridgeConn.Close()

			err := handleConnection(dbusConn, bridgeConn)
			if err != nil {
				log.Printf("failed to handle connection: %v\n", err)
			}

			err = bridgeConn.Close()
			if err != nil {
				log.Printf("failed to close connection: %v\n", err)
			}
		}()
	}
}

// isThereProcessUsingSocket checks if there is a process using the socket at the given path
func isThereProcessUsingSocket(socketPath string) (bool, error) {
	// Read /proc/net/unix to find the internal kernel inode for this path
	data, err := os.ReadFile("/proc/net/unix")
	if err != nil {
		return false, fmt.Errorf("failed to read /proc/net/unix: %w", err)
	}

	var kernelInode string
	lines := strings.SplitSeq(string(data), "\n")
	for line := range lines {
		// The last column contains the path. We check if it matches our socketPath.
		if strings.HasSuffix(line, " "+socketPath) {
			fields := strings.Fields(line)
			if len(fields) >= 7 {
				// The 7th column is the Inode used by the kernel for this connection
				kernelInode = fields[6]
				break
			}
		}
	}

	// If the path is not in /proc/net/unix, no process is actively listening
	if kernelInode == "" {
		return false, nil
	}

	// Search for this specific inode in all running processes
	targetLink := fmt.Sprintf("socket:[%s]", kernelInode)
	processes, err := filepath.Glob("/proc/[0-9]*")
	if err != nil {
		return false, fmt.Errorf("failed to list processes: %w", err)
	}

	for _, proc := range processes {
		fdPath := filepath.Join(proc, "fd")
		fds, err := os.ReadDir(fdPath)
		if err != nil {
			// Process might have exited or permission denied
			continue
		}

		for _, fd := range fds {
			// Path to the link '/proc/[pid]/fd/[fd]'
			linkPath := filepath.Join(filepath.Join(fdPath, fd.Name()))
			link, err := os.Readlink(linkPath)
			if err != nil {
				continue
			}

			if link == targetLink {
				// Match found: at least one process is holding this socket
				return true, nil
			}
		}
	}

	return false, nil
}

// handleConnection establishes a connection handler for a newly accepted container connection,
// linking the D-Bus connection and the bridge socket.
func handleConnection(dbusConn *dbus.Conn, bridgeConn *bridge.Conn) error {
	handler := newConnHandler(&ConnHandlerConfig{
		DbusConn:   dbusConn,
		BridgeConn: variant.NewReadWriter(bridgeConn, writer.NewWithMutex(bridgeConn)),
	})
	defer handler.Close()

	err := handler.Handle()
	if err != nil {
		return fmt.Errorf("failed to handle connection: %w", err)
	}

	err = handler.Close()
	if err != nil {
		return fmt.Errorf("failed to close handler: %w", err)
	}

	return nil
}

# Container Notification Bridge

Container Notification Bridge is a service that enables containers (Docker, Podman, etc.) to send desktop notifications to the host machine
by implementing the `org.freedesktop.Notifications` DBus interface.

## How it Works

The system consists of two components:

- **Container Service**: Runs inside the container, implements the notification interface, and forwards notifications to the host via a Unix
  socket.

- **Host Service**: Runs on the host machine, listens to the Unix socket, and displays the received notifications using the host's
  notification system.

## Installation

### Using Go

You can install the binary directly using Go:

```bash
go install github.com/LucasAVasco/container-notification-bridge@latest
```

### Building from Source

To build binaries for multiple architectures (`amd64`, `armv7l`, `aarch64`), run:

```bash
./build.sh
```

The resulting binaries will be placed in the `build/` directory.

## Usage

### Configuration

Both the host and container services use the `CONTAINER_NOTIFICATION_BRIDGE_SOCKET` environment variable to determine the path of the
communication socket.

- **Default value**: `/container-notification-bridge/socket`

### Running the Host Service

Run the service on your host machine:

```bash
export CONTAINER_NOTIFICATION_BRIDGE_SOCKET=/tmp/container-notification-bridge.sock
container-notification-bridge host
```

### Running the Container Service

Run the service inside your container. You must mount the socket file from the host into the container.

**Example with Docker:**

```bash
docker run --it \
  -e CONTAINER_NOTIFICATION_BRIDGE_SOCKET=/tmp/container-notification-bridge.sock \
  -v /tmp/container-notification-bridge.sock:/tmp/container-notification-bridge.sock \
  your-image container-notification-bridge container
```

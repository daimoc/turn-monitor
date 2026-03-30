# TURN Monitor

A Go tool built with Pion WebRTC for monitoring and analyzing WebRTC connection performance over a TURN server.

## Description

This program establishes a point-to-point WebRTC connection forced through a TURN server (Traversal Using Relays around NAT) and collects detailed statistics on connection performance, including:

- **RTT (Round Trip Time)** : Round-trip latency
- **Jitter** : Latency variation
- **Packet Loss** : Number of lost packets
- **Bitrate** : Bandwidth used
- **Prometheus Exporter** : Real-time metrics export for monitoring and dashboarding

## Prerequisites

- Go 1.24+
- An accessible TURN server (e.g., coturn)
- Docker & Docker Compose (for the monitoring stack)
- Go dependencies installed

## Architecture

![Architecture diagram](./docs/architecture.svg)

## Installation

```bash
# Clone the repository
git clone <your-repo>
cd turn-monitor

# Download dependencies
go mod download

# Build the program
go build -o turn-monitor main.go
```

## Usage

### With default parameters

```bash
./turn-monitor
```

Default parameters:
- TURN URL: `turn:TURN_IP:3478`
- Username: `user`
- Password: `pass`

### With custom parameters

```bash
./turn-monitor \
  -turnurl "turn:your.server.com:3478" \
  -username "your-username" \
  -password "your-password"
```

### Available options

| Option | Description | Default |
|--------|-------------|---------|
| `-turnurl` | TURN server URL | `turn:TURN_IP:3478` |
| `-username` | Username for TURN server | `user` |
| `-password` | Password for TURN server | `pass` |
| `-metrics-addr` | Prometheus metrics address | `:2112` |
| `-video-bitrate` | Video bitrate in kbps | `1000` |
| `-video` | Enable video track | `true` |

### Example with a coturn server

```bash
./turn-monitor \
  -turnurl "turn:stun.example.com:3478" \
  -username "testuser" \
  -password "testpass123"
```

## Monitoring Stack (Local Environment)

A complete monitoring stack including Prometheus and Grafana is provided via Docker Compose.

### Quick Start

1.  **Configure credentials**: Edit `docker-compose.yml` and replace the placeholder values:
    ```yaml
    command: ["-turnurl", "turn:YOUR_TURN_IP:3478", "-username", "YOUR_USER", "-password", "YOUR_PASS"]
    ```
2.  **Launch the stack**:
    ```bash
    docker-compose up --build
    ```
3.  **Access the interfaces**:
    -   **Grafana**: `http://localhost:3000` (Anonymous Admin access enabled)
    -   **Prometheus**: `http://localhost:9090`
    -   **App Metrics**: `http://localhost:2112/metrics`

### Metrics Exported

| Metric Name | Type | Labels | Description |
|-------------|------|--------|-------------|
| `webrtc_ice_rtt_seconds` | Gauge | `peer_label` | Current ICE Candidate Pair RTT |
| `webrtc_jitter_seconds` | Gauge | `peer_label` | Current Jitter |
| `webrtc_packets_lost_total` | Gauge | `peer_label` | Total packets lost |
| `webrtc_bytes_sent_total` | Gauge | `peer_label` | Total bytes sent |
| `webrtc_bytes_received_total` | Gauge | `peer_label` | Total bytes received |
| `webrtc_peer_connection_state`| Gauge | `peer_label` | 0:New, 1:Connecting, 2:Connected, 3:Disc, 4:Fail, 5:Closed |
| `webrtc_track_jitter_seconds` | Gauge | `peer_label, ssrc, mime_type` | Jitter per track |

## How it works

1. **Create WebRTC peers** : Establishes two WebRTC connections (sender and receiver)
2. **TURN configuration** : Forces routing through the TURN server with `ICETransportPolicyRelay`
3. **Audio stream creation** : Creates an audio stream with Opus codec
4. **SDP exchange** : Negotiates parameters between peers
5. **Wait for ICE connection** : Waits for the connection to be established via the TURN server
6. **Audio transmission** : Sends audio samples every 20ms
7. **Statistics collection** : Displays statistics every 5 seconds

## Output

The program displays statistics in real-time:

```
[SENDER] ICE RTT: 45.32 ms
[SENDER] Bitrate: 128.50 kbps
[RECEIVER] Jitter: 2.15 ms | Lost: 0
[RECEIVER] ICE RTT: 46.12 ms
...
```

### Displayed metrics

- **ICE RTT** : Latency measured by the ICE agent (nominated pair)
- **Jitter** : Latency variation for reception
- **Packets Lost** : Number of audio packets lost
- **Bitrate** : Bitrate in kilobits per second

## Use cases

- Test TURN server configuration
- Measure relay connection performance
- Diagnose latency and packet loss issues
- Validate available bandwidth
- Monitor TURN connection quality in production

## Limitations

- Simulates minimal audio and video stream (null data)
- Statistics displayed every 5 seconds
- No data persistence (real-time logs only)

## Dependencies

- `github.com/pion/webrtc/v4` : WebRTC framework for Go
- `github.com/prometheus/client_golang` : Prometheus instrumentation
- Go standard libraries

## Author

Damien Fétis

## License

This project is licensed under the Apache-2.0 License - see the [LICENSE](LICENSE) file for details.
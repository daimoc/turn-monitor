package main

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	metricICERTT = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "webrtc_ice_rtt_seconds",
		Help: "Current ICE Candidate Pair Round Trip Time in seconds",
	}, []string{"probe_name", "probe_ip", "peer_label"})

	metricJitter = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "webrtc_jitter_seconds",
		Help: "Current Jitter in seconds",
	}, []string{"probe_name", "probe_ip", "peer_label"})

	metricPacketsLost = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "webrtc_packets_lost_total",
		Help: "Total number of packets lost",
	}, []string{"probe_name", "probe_ip", "peer_label"})

	metricBytesSent = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "webrtc_bytes_sent_total",
		Help: "Total number of bytes sent",
	}, []string{"probe_name", "probe_ip", "peer_label"})

	metricBytesReceived = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "webrtc_bytes_received_total",
		Help: "Total number of bytes received",
	}, []string{"probe_name", "probe_ip", "peer_label"})

	metricPCState = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "webrtc_peer_connection_state",
		Help: "Current PeerConnection state (0:New, 1:Connecting, 2:Connected, 3:Disconnected, 4:Failed, 5:Closed)",
	}, []string{"probe_name", "probe_ip", "peer_label"})

	metricTrackPacketsReceived = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "webrtc_track_packets_received_total",
		Help: "Total number of packets received for a track",
	}, []string{"probe_name", "probe_ip", "peer_label", "ssrc", "mime_type"})

	metricTrackBytesReceived = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "webrtc_track_bytes_received_total",
		Help: "Total number of bytes received for a track",
	}, []string{"probe_name", "probe_ip", "peer_label", "ssrc", "mime_type"})

	metricTrackJitter = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "webrtc_track_jitter_seconds",
		Help: "Current Jitter for a track",
	}, []string{"probe_name", "probe_ip", "peer_label", "ssrc", "mime_type"})

	metricTrackPacketsLost = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "webrtc_track_packets_lost_total",
		Help: "Total number of packets lost for a track",
	}, []string{"probe_name", "probe_ip", "peer_label", "ssrc", "mime_type"})
)

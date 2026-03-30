package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/pion/interceptor"
	"github.com/pion/interceptor/pkg/stats"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"net/http"
)

const statsInterval = time.Second * 5

var (
	pName string
	pIP   string
)

func main() {

	turnURL := flag.String("turnurl", "turn:TURN_IP:3478", "TURN server URL")
	username := flag.String("username", "user", "TURN server username")
	password := flag.String("password", "pass", "TURN server password")
	metricsAddr := flag.String("metrics-addr", ":2112", "Prometheus metrics address")
	videoBitrate := flag.Int("video-bitrate", 1000, "Video bitrate in kbps")
	videoEnabled := flag.Bool("video", true, "Enable video track")
	probeName := flag.String("probe-name", "default", "Probe name for labels")
	probeIP := flag.String("probe-ip", "unknown", "Probe IP for labels")
	flag.Parse()

	pName = *probeName
	pIP = *probeIP

	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Printf("Starting metrics server on %s", *metricsAddr)
		if err := http.ListenAndServe(*metricsAddr, nil); err != nil {
			log.Fatalf("Metrics server failed: %v", err)
		}
	}()

	config := webrtc.Configuration{
		ICETransportPolicy: webrtc.ICETransportPolicyRelay,
		ICEServers: []webrtc.ICEServer{
			{
				URLs:       []string{*turnURL},
				Username:   *username,
				Credential: *password,
			},
		},
	}

	log.Println("Starting WebRTC test with TURN server:", *turnURL)

	// Create peers

	m := &webrtc.MediaEngine{}
	m.RegisterDefaultCodecs()

	i := &interceptor.Registry{}

	statsInterceptorFactory, err := stats.NewInterceptor()
	if err != nil {
		panic(err)
	}
	var statsGetter stats.Getter
	statsInterceptorFactory.OnNewPeerConnection(func(_ string, g stats.Getter) {
		statsGetter = g
	})

	i.Add(statsInterceptorFactory)

	if err := webrtc.RegisterDefaultInterceptors(m, i); err != nil {
		panic(err)
	}

	api := webrtc.NewAPI(
		webrtc.WithMediaEngine(m),
		webrtc.WithInterceptorRegistry(i),
	)

	sender, _ := api.NewPeerConnection(config)
	receiver, _ := api.NewPeerConnection(config)

	setupDebug(sender, "SENDER")
	setupDebug(receiver, "RECEIVER")

	// Create audio track
	audioTrack, _ := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus},
		"audio", "pion",
	)

	_, _ = sender.AddTrack(audioTrack)

	var videoTrack *webrtc.TrackLocalStaticSample
	if *videoEnabled {
		// Create video track
		videoTrack, _ = webrtc.NewTrackLocalStaticSample(
			webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8},
			"video", "pion",
		)
		_, _ = sender.AddTrack(videoTrack)
	}

	receiver.OnTrack(func(track *webrtc.TrackRemote, receiver *webrtc.RTPReceiver) {
		log.Printf("Receiver got track: %s (SSRC: %d)\n", track.Codec().MimeType, track.SSRC())

		go func() {
			// Print the stats for this individual track
			ssrc := fmt.Sprintf("%d", track.SSRC())
			mimeType := track.Codec().MimeType
			label := "RECEIVER"
			for {
				stats := statsGetter.Get(uint32(track.SSRC()))

				fmt.Printf("Stats for: %s\n", mimeType)
				fmt.Println(stats.InboundRTPStreamStats)

				metricTrackPacketsReceived.WithLabelValues(pName, pIP, label, ssrc, mimeType).Set(float64(stats.InboundRTPStreamStats.PacketsReceived))
				metricTrackBytesReceived.WithLabelValues(pName, pIP, label, ssrc, mimeType).Set(float64(stats.InboundRTPStreamStats.BytesReceived))
				metricTrackJitter.WithLabelValues(pName, pIP, label, ssrc, mimeType).Set(stats.InboundRTPStreamStats.Jitter)
				metricTrackPacketsLost.WithLabelValues(pName, pIP, label, ssrc, mimeType).Set(float64(stats.InboundRTPStreamStats.PacketsLost))

				time.Sleep(statsInterval)
			}
		}()

		go func() {
			for {
				_, _, err := track.ReadRTP()
				if err != nil {
					return
				}
			}
		}()
	})

	// SDP exchange
	offer, err := sender.CreateOffer(nil)
	if err != nil {
		panic(err)
	}

	gatherComplete := webrtc.GatheringCompletePromise(sender)

	err = sender.SetLocalDescription(offer)
	if err != nil {
		panic(err)
	}
	<-gatherComplete

	err = receiver.SetRemoteDescription(*sender.LocalDescription())
	if err != nil {
		panic(err)
	}

	answer, err := receiver.CreateAnswer(nil)
	if err != nil {
		panic(err)
	}

	gatherComplete = webrtc.GatheringCompletePromise(receiver)

	err = receiver.SetLocalDescription(answer)
	if err != nil {
		panic(err)
	}
	<-gatherComplete

	err = sender.SetRemoteDescription(*receiver.LocalDescription())
	if err != nil {
		panic(err)
	}

	// Print SDP for debugging
	log.Println("Sender SDP:\n", sender.LocalDescription().SDP)
	log.Println("Receiver SDP:\n", receiver.LocalDescription().SDP)

	// Wait ICE connected
	waitICE(sender, "SENDER")
	waitICE(receiver, "RECEIVER")

	log.Println("ICE connected (relay forced)")

	// Audio loop (Opus usually 20ms)
	go func() {
		ticker := time.NewTicker(20 * time.Millisecond)
		for range ticker.C {
			err := audioTrack.WriteSample(
				media.Sample{
					Data:     []byte{0x00}, // dummy audio
					Duration: 20 * time.Millisecond,
				})
			if err != nil {
				return
			}
		}
	}()

	// Video loop (30 FPS)
	if *videoEnabled {
		go func() {
			// Calculate packet size to match target bitrate
			// bitrate (kbps) * 1000 / 8 (bytes) / 30 (fps)
			frameSize := (*videoBitrate * 1000 / 8) / 30
			if frameSize <= 0 {
				frameSize = 1
			}
			dummyFrame := make([]byte, frameSize)

			ticker := time.NewTicker(33 * time.Millisecond) // ~30 FPS
			for range ticker.C {
				err := videoTrack.WriteSample(
					media.Sample{
						Data:     dummyFrame,
						Duration: 33 * time.Millisecond,
					})
				if err != nil {
					return
				}
			}
		}()
	}

	// Stats loop
	ticker := time.NewTicker(5 * time.Second)
	for range ticker.C {
		logStats(sender, "SENDER")
		logStats(receiver, "RECEIVER")
	}
}

func waitICE(pc *webrtc.PeerConnection, label string) {

	timeout := time.After(15 * time.Second)

	for {
		select {

		case <-timeout:
			log.Fatalf("%s ICE timeout", label)

		default:
			state := pc.ICEConnectionState()

			if state == webrtc.ICEConnectionStateConnected ||
				state == webrtc.ICEConnectionStateCompleted {
				return
			}

			time.Sleep(500 * time.Millisecond)
		}
	}
}

func setupDebug(pc *webrtc.PeerConnection, label string) {

	pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		fmt.Println(label, "Connection state:", state.String())
		var val float64
		switch state {
		case webrtc.PeerConnectionStateNew:
			val = 0
		case webrtc.PeerConnectionStateConnecting:
			val = 1
		case webrtc.PeerConnectionStateConnected:
			val = 2
		case webrtc.PeerConnectionStateDisconnected:
			val = 3
		case webrtc.PeerConnectionStateFailed:
			val = 4
		case webrtc.PeerConnectionStateClosed:
			val = 5
		}
		metricPCState.WithLabelValues(pName, pIP, label).Set(val)
	})

	pc.OnICEConnectionStateChange(func(state webrtc.ICEConnectionState) {
		fmt.Println(label, "ICE state:", state.String())
	})

	pc.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c != nil {
			fmt.Println(label, "candidate:", c.String())
		}
	})
}

func logStats(pc *webrtc.PeerConnection, label string) {

	stats := pc.GetStats()

	for _, s := range stats {

		switch stat := s.(type) {

		case webrtc.ICECandidatePairStats:
			if stat.Nominated {
				fmt.Printf("[%s] ICE RTT: %.2f ms\n",
					label,
					stat.CurrentRoundTripTime*1000)
				metricICERTT.WithLabelValues(pName, pIP, label).Set(stat.CurrentRoundTripTime)
			}

		case webrtc.RemoteInboundRTPStreamStats:
			fmt.Printf("[%s] Jitter: %.2f ms | Lost: %d\n",
				label,
				stat.Jitter*1000,
				stat.PacketsLost)
			metricJitter.WithLabelValues(pName, pIP, label).Set(stat.Jitter)
			metricPacketsLost.WithLabelValues(pName, pIP, label).Set(float64(stat.PacketsLost))

		case webrtc.OutboundRTPStreamStats:
			fmt.Printf("[%s] Bitrate: %.2f kbps\n",
				label,
				float64(stat.BytesSent*8)/1000)
			metricBytesSent.WithLabelValues(pName, pIP, label).Set(float64(stat.BytesSent))

		case webrtc.InboundRTPStreamStats:
			metricBytesReceived.WithLabelValues(pName, pIP, label).Set(float64(stat.BytesReceived))
		}
	}
}

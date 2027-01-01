package webrtcstream

import (
	"strings"
	"testing"

	"github.com/pion/webrtc/v4"

	"efireostreamer/internal/media"
	"efireostreamer/internal/player"
	"efireostreamer/internal/sysaudio"
)

func TestBuildWebRTCFFmpegArgs(t *testing.T) {
	videoSnap := player.Snapshot{
		Mode:    player.ModeMedia,
		Quality: player.Quality360p,
		CurrentTrack: &media.Track{
			ID:   0,
			Path: "/tmp/movie.mp4",
			Kind: media.KindVideo,
		},
	}
	vArgs, vStdin := buildWebRTCFFmpegArgs(videoSnap, nil, 12.5, 5000, 5002)
	if vStdin {
		t.Fatalf("expected video media mode not to use stdin")
	}
	joined := strings.Join(vArgs, " ")
	for _, want := range []string{"libx264", "baseline", "libopus", "rtp://127.0.0.1:5000", "rtp://127.0.0.1:5002", "-ss 12.50", "min(360,ih)"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("video args missing %q: %s", want, joined)
		}
	}

	audioOnlySnap := videoSnap
	audioOnlySnap.Quality = player.QualityAudio
	aArgs, aStdin := buildWebRTCFFmpegArgs(audioOnlySnap, nil, 0, 5000, 5002)
	if aStdin {
		t.Fatalf("expected audio-only media mode not to use stdin")
	}
	joinedAudio := strings.Join(aArgs, " ")
	if !strings.Contains(joinedAudio, "-vn") || !strings.Contains(joinedAudio, "libopus") || strings.Contains(joinedAudio, "libx264") {
		t.Fatalf("unexpected audio-only args: %s", joinedAudio)
	}

	sysSnap := player.Snapshot{Mode: player.ModeSystemAudio}
	b := sysaudio.NewBroadcaster(sysaudio.Options{})
	sArgs, sStdin := buildWebRTCFFmpegArgs(sysSnap, b, 0, 5000, 5002)
	if !sStdin {
		t.Fatalf("expected system-audio mode to use stdin")
	}
	joinedSys := strings.Join(sArgs, " ")
	if !strings.Contains(joinedSys, "pipe:0") || !strings.Contains(joinedSys, "libopus") {
		t.Fatalf("unexpected system-audio args: %s", joinedSys)
	}
}

func TestHubHandleOfferAndCleanup(t *testing.T) {
	eng := player.NewEngine(player.Config{
		Mode:     player.ModeMedia,
		Tracks:   []media.Track{{ID: 0, Title: "Test", Kind: media.KindAudio, Duration: 60}},
		AutoPlay: false, // keep FFmpeg from launching in unit test
	})
	defer eng.Close()

	hub, err := NewHub(Config{Engine: eng})
	if err != nil {
		t.Fatalf("NewHub: %v", err)
	}
	defer hub.Close()

	clientPC, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatalf("client pc: %v", err)
	}
	defer clientPC.Close()

	if _, err := clientPC.AddTransceiverFromKind(webrtc.RTPCodecTypeAudio, webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionRecvonly}); err != nil {
		t.Fatal(err)
	}
	if _, err := clientPC.AddTransceiverFromKind(webrtc.RTPCodecTypeVideo, webrtc.RTPTransceiverInit{Direction: webrtc.RTPTransceiverDirectionRecvonly}); err != nil {
		t.Fatal(err)
	}

	offer, err := clientPC.CreateOffer(nil)
	if err != nil {
		t.Fatalf("CreateOffer: %v", err)
	}
	if err := clientPC.SetLocalDescription(offer); err != nil {
		t.Fatalf("SetLocalDescription: %v", err)
	}

	answerSDP, err := hub.HandleOffer(offer.SDP)
	if err != nil {
		t.Fatalf("HandleOffer: %v", err)
	}
	if !strings.Contains(answerSDP, "m=audio") || !strings.Contains(answerSDP, "m=video") {
		t.Fatalf("expected answer SDP to contain m=audio and m=video, got:\n%s", answerSDP)
	}
	if hub.PeerCount() != 1 {
		t.Fatalf("expected PeerCount=1, got %d", hub.PeerCount())
	}
}

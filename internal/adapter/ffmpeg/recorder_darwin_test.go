package ffmpeg

import "testing"

func TestAVDeviceName(t *testing.T) {
	for line, want := range map[string]string{
		"[AVFoundation indev @ 0x1] [0] BlackHole 2ch  [uid:BlackHole2ch_UID]": "BlackHole 2ch",
		"[AVFoundation indev @ 0x1] [1] MacBook Pro Microphone":                "MacBook Pro Microphone",
	} {
		match := avDevice.FindStringSubmatch(line)
		if match == nil || match[2] != want {
			t.Errorf("%q: got %q, want %q", line, match, want)
		}
	}
}

package tutor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// ElevenLabs reads with the voice of the recorded explanations (ADR-028), so
// she hears the same friend.
type ElevenLabs struct {
	// BaseURL replaces the API's address, for tests.
	BaseURL string
}

const (
	elevenLabsURL = "https://api.elevenlabs.io"
	voiceID       = "kUd9pEWar2e71yJYRR69" // Bárbara, European Portuguese
	voiceModel    = "eleven_v4"

	maxAudio = 4 << 20 // a reading is about 0.2 MB
)

// Speak implements Speaker. Only the text is sent.
func (c ElevenLabs) Speak(ctx context.Context, key, text string) ([]byte, error) {
	base := elevenLabsURL
	if c.BaseURL != "" {
		base = c.BaseURL
	}
	body, err := json.Marshal(map[string]string{"text": text, "model_id": voiceModel})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/text-to-speech/"+voiceID+"?output_format=mp3_44100_64", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("xi-api-key", key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("elevenlabs: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		// The status says enough for the log. The body could repeat the text.
		err := fmt.Errorf("elevenlabs: status %d", resp.StatusCode)
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			err = fmt.Errorf("%w: %w", ErrRejected, err)
		}
		return nil, err
	}
	mp3, err := io.ReadAll(io.LimitReader(resp.Body, maxAudio+1))
	if err != nil {
		return nil, fmt.Errorf("elevenlabs: %w", err)
	}
	if len(mp3) > maxAudio || !isMP3(mp3) {
		return nil, errors.New("elevenlabs: the reply is not a recording")
	}
	return mp3, nil
}

// isMP3 looks for a tag or a frame at the start: anything else would be kept
// and played as if it were her reply.
func isMP3(b []byte) bool {
	return bytes.HasPrefix(b, []byte("ID3")) || (len(b) > 1 && b[0] == 0xff && b[1]&0xe0 == 0xe0)
}

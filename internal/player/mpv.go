package player

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Player defines the interface for video/audio playback
type Player interface {
	Play(ctx context.Context, videoID, title string) error
}

// MPVPlayer implements audio playback using MPV
type MPVPlayer struct{}

// NewMPVPlayer creates a new MPV player instance
func NewMPVPlayer() *MPVPlayer {
	return &MPVPlayer{}
}

// Play plays audio from a YouTube video using MPV
func (p *MPVPlayer) Play(ctx context.Context, videoID, title string) error {
	// Get best audio URL via yt-dlp
	audioURL, err := p.getAudioURL(ctx, videoID)
	if err != nil {
		return err
	}

	// Play with mpv (audio only)
	return p.playWithMPV(ctx, audioURL, title)
}

// getAudioURL retrieves the best audio URL using yt-dlp
func (p *MPVPlayer) getAudioURL(ctx context.Context, videoID string) (string, error) {
	cmd := exec.CommandContext(ctx, "yt-dlp", "-f", "bestaudio", "-g",
		"https://www.youtube.com/watch?v="+videoID)
	cmd.Stderr = os.Stdout

	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("yt-dlp failed: %w", err)
	}

	audioURL := strings.TrimSpace(string(output))
	if audioURL == "" {
		return "", fmt.Errorf("failed to get audio URL")
	}

	return audioURL, nil
}

// playWithMPV plays the audio URL using MPV
func (p *MPVPlayer) playWithMPV(ctx context.Context, audioURL, title string) error {
	args := []string{"--no-video"}

	if strings.TrimSpace(title) != "" {
		args = append(args, "--force-media-title="+title)
	}

	args = append(args, audioURL)

	mpv := exec.CommandContext(ctx, "mpv", args...)
	mpv.Stdout = os.Stdout
	mpv.Stderr = os.Stderr

	if err := mpv.Run(); err != nil {
		return fmt.Errorf("mpv playback failed: %w", err)
	}

	return nil
}

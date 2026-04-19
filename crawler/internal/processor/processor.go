package processor

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/deeptrack/crawler/internal/types"
	"github.com/google/uuid"
)

// Processor handles video extraction and segment creation
type Processor struct {
	ffmpegPath      string
	segmentDuration int // seconds
	frameSampleRate int // every Nth frame
	workDir         string
}

// NewProcessor creates a new video processor
func NewProcessor(ffmpegPath string, segmentDuration, frameSampleRate int, workDir string) *Processor {
	return &Processor{
		ffmpegPath:      ffmpegPath,
		segmentDuration: segmentDuration,
		frameSampleRate: frameSampleRate,
		workDir:         workDir,
	}
}

// ExtractSegments extracts video segments from a candidate
func (p *Processor) ExtractSegments(ctx context.Context, candidate *types.Candidate) ([]*types.Segment, error) {
	if candidate.RawPath == "" {
		return nil, fmt.Errorf("candidate has no raw media path")
	}

	// Get video duration
	duration, err := p.getVideoDuration(candidate.RawPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get video duration: %w", err)
	}

	// Calculate segment boundaries
	segments := make([]*types.Segment, 0)
	for startTime := 0; startTime < duration; startTime += p.segmentDuration {
		endTime := startTime + p.segmentDuration
		if endTime > duration {
			endTime = duration
		}

		segment := &types.Segment{
			ID:          uuid.New().String(),
			CandidateID: candidate.ID,
			StartTime:   startTime * 1000, // Convert to milliseconds
			EndTime:     endTime * 1000,
			CreatedAt:   time.Now(),
		}

		// Extract frames for this segment
		framePath := filepath.Join(p.workDir, fmt.Sprintf("segment_%s_frames", segment.ID))
		frameCount, err := p.extractFrames(ctx, candidate.RawPath, startTime, endTime, framePath)
		if err != nil {
			return nil, fmt.Errorf("failed to extract frames: %w", err)
		}

		segment.FrameCount = frameCount
		segment.StoragePath = framePath
		segments = append(segments, segment)
	}

	return segments, nil
}

// ExtractKeyFrames extracts key frames from a video segment
func (p *Processor) ExtractKeyFrames(ctx context.Context, videoPath string, startTime, endTime int) ([][]byte, error) {
	frameDir := filepath.Join(p.workDir, fmt.Sprintf("frames_%d_%d", startTime, endTime))

	// Use ffmpeg to extract frames at specified sample rate
	cmd := exec.CommandContext(ctx,
		p.ffmpegPath,
		"-i", videoPath,
		"-ss", fmt.Sprintf("%d", startTime),
		"-to", fmt.Sprintf("%d", endTime),
		"-vf", fmt.Sprintf("fps=1/%d", p.frameSampleRate),
		filepath.Join(frameDir, "frame_%03d.jpg"),
	)

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg frame extraction failed: %w", err)
	}

	// Read frames and return as byte arrays
	// This is a simplified approach - in production, you might stream or use a more efficient method
	frames := make([][]byte, 0)
	// Read from frameDir and append to frames...

	return frames, nil
}

// getVideoDuration gets the duration of a video in seconds
func (p *Processor) getVideoDuration(videoPath string) (int, error) {
	cmd := exec.Command(p.ffmpegPath,
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1:nokey=1",
		videoPath,
	)

	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("failed to get video duration: %w", err)
	}

	var duration int
	_, err = fmt.Sscanf(string(output), "%d", &duration)
	if err != nil {
		return 0, fmt.Errorf("failed to parse duration: %w", err)
	}

	return duration, nil
}

// extractFrames extracts frames from a video segment
func (p *Processor) extractFrames(ctx context.Context, videoPath string, startTime, endTime int, outputDir string) (int, error) {
	cmd := exec.CommandContext(ctx,
		p.ffmpegPath,
		"-i", videoPath,
		"-ss", fmt.Sprintf("%d", startTime),
		"-to", fmt.Sprintf("%d", endTime),
		"-vf", fmt.Sprintf("fps=1/%d", p.frameSampleRate),
		"-q:v", "2",
		filepath.Join(outputDir, "frame_%04d.jpg"),
	)

	if err := cmd.Run(); err != nil {
		return 0, fmt.Errorf("ffmpeg extraction failed: %w", err)
	}

	// Count extracted frames (simplified)
	frameCount := (endTime - startTime) / p.frameSampleRate
	return frameCount, nil
}

// NormalizeImage normalizes an image for embedding
func (p *Processor) NormalizeImage(imagePath string) error {
	// Use ffmpeg to normalize the image
	// Convert to standard size, format, etc.

	cmd := exec.Command(p.ffmpegPath,
		"-i", imagePath,
		"-vf", "scale=224:224",
		"-f", "image2",
		imagePath+".normalized.jpg",
	)

	return cmd.Run()
}

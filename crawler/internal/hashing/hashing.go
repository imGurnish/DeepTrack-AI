package hashing

import (
	"crypto/sha256"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
)

// PerceptualHasher generates perceptual hashes for images
type PerceptualHasher struct {
	hashSize int // typically 8 or 16
}

// NewPerceptualHasher creates a new hasher
func NewPerceptualHasher(hashSize int) *PerceptualHasher {
	return &PerceptualHasher{
		hashSize: hashSize,
	}
}

// HashFile computes SHA256 hash of a file
func HashFile(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

// HashImage generates a perceptual hash for an image
// Simplified: returns a simple descriptor based on image properties
func (ph *PerceptualHasher) HashImage(imagePath string) (string, error) {
	file, err := os.Open(imagePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	img, _, err := image.DecodeConfig(file)
	if err != nil {
		return "", fmt.Errorf("failed to decode image: %w", err)
	}

	// Simple descriptor: width, height, color depth
	// In production, use actual perceptual hashing (e.g., aHash, pHash, dHash)
	descriptor := fmt.Sprintf("img_%dx%d", img.Width, img.Height)
	return descriptor, nil
}

// TamperDetector detects signs of tampering or modification
type TamperDetector struct {
}

// NewTamperDetector creates a new tamper detector
func NewTamperDetector() *TamperDetector {
	return &TamperDetector{}
}

// DetectCropping detects if an image has been cropped
func (td *TamperDetector) DetectCropping(originalImg string, comparisonImg string) (bool, error) {
	// Compare dimensions to detect crop
	// In production: use actual computer vision techniques

	file1, err := os.Open(originalImg)
	if err != nil {
		return false, err
	}
	defer file1.Close()

	file2, err := os.Open(comparisonImg)
	if err != nil {
		return false, err
	}
	defer file2.Close()

	cfg1, _, err := image.DecodeConfig(file1)
	if err != nil {
		return false, err
	}

	cfg2, _, err := image.DecodeConfig(file2)
	if err != nil {
		return false, err
	}

	// If dimensions are smaller, likely cropped
	if cfg2.Width < cfg1.Width || cfg2.Height < cfg1.Height {
		return true, nil
	}

	return false, nil
}

// DetectLogoRemoval detects if logo/watermark has been removed
func (td *TamperDetector) DetectLogoRemoval(originalImg string, comparisonImg string) (bool, error) {
	// Placeholder: In production, use object detection to find removed logos
	return false, nil
}

// DetectOverlay detects if overlays or stickers have been added
func (td *TamperDetector) DetectOverlay(imageWithOverlay string) (bool, error) {
	// Placeholder: In production, detect added text/stickers
	return false, nil
}

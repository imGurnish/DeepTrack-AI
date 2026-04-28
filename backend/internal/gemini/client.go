package gemini

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// Client wraps the Gemini generative AI client.
var client *genai.Client

// Init initialises the Gemini API client using the GEMINI_API_KEY env var.
func Init() error {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return fmt.Errorf("GEMINI_API_KEY not set")
	}

	ctx := context.Background()
	c, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return fmt.Errorf("gemini.NewClient: %w", err)
	}
	client = c
	log.Println("✅ Gemini AI client initialised")
	return nil
}

// Close shuts down the Gemini client.
func Close() {
	if client != nil {
		client.Close()
	}
}

// IsAvailable returns true if the Gemini client was successfully initialised.
func IsAvailable() bool {
	return client != nil
}

// ─── Embedding ───────────────────────────────────────────────────────────────

// EmbedText generates a 768-dim embedding for a text description using
// the text-embedding-004 model.
func EmbedText(ctx context.Context, text string) ([]float32, error) {
	em := client.EmbeddingModel("text-embedding-004")
	res, err := em.EmbedContent(ctx, genai.Text(text))
	if err != nil {
		return nil, fmt.Errorf("embed text: %w", err)
	}
	if res == nil || res.Embedding == nil {
		return nil, fmt.Errorf("empty embedding response")
	}
	return res.Embedding.Values, nil
}

// ─── Vision Analysis ─────────────────────────────────────────────────────────

// AnalyseMediaFromURL uses Gemini's multimodal model to describe what a media
// URL likely contains based on its URL, title and description. Returns a
// structured content description suitable for embedding comparison.
func AnalyseMediaFromURL(ctx context.Context, title, description, sourceURL string) (string, error) {
	model := client.GenerativeModel("gemini-1.5-flash")
	model.SetTemperature(0.1)

	prompt := fmt.Sprintf(`You are a sports media piracy detection system. Analyse the following candidate media and provide a structured content description focusing on:
1. What sport and event this likely contains
2. Whether this appears to be official or unauthorized content
3. Key identifying features (teams, players, venue, broadcast overlays)
4. Potential piracy indicators (re-encoding, cropping, watermark removal, unofficial branding)

Title: %s
Description: %s
Source URL: %s

Provide a concise structured analysis in 3-4 sentences.`, title, description, sourceURL)

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return "", fmt.Errorf("analyse media: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("empty analysis response")
	}

	text, ok := resp.Candidates[0].Content.Parts[0].(genai.Text)
	if !ok {
		return "", fmt.Errorf("unexpected response type")
	}
	return string(text), nil
}

// ─── Similarity ──────────────────────────────────────────────────────────────

// CosineSimilarity computes the cosine similarity between two embedding vectors.
// Returns a value between 0.0 and 100.0.
func CosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}

	var dot, normA, normB float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	similarity := dot / (math.Sqrt(normA) * math.Sqrt(normB))
	// Normalise from [-1, 1] to [0, 100]
	return math.Max(0, math.Min(100, (similarity+1)*50))
}

// ─── Tampering Assessment ────────────────────────────────────────────────────

// AssessTampering uses Gemini to evaluate potential tampering indicators
// in a candidate media based on its metadata. Returns a tampering score 0-100
// and a text explanation.
func AssessTampering(ctx context.Context, title, description, sourceURL string) (float64, string, error) {
	model := client.GenerativeModel("gemini-1.5-flash")
	model.SetTemperature(0.1)

	prompt := fmt.Sprintf(`You are an expert in digital media forensics for sports content piracy detection. Evaluate the following media for tampering indicators.

Rate the tampering likelihood from 0 to 100 where:
- 0-20: Likely original/official content
- 20-50: Minor modifications (compression, resize)
- 50-80: Significant modifications (cropping, overlay removal, re-branding)
- 80-100: Heavy tampering (watermark removal, content splicing, speed changes)

Title: %s
Description: %s
Source URL: %s

Respond in EXACTLY this format:
SCORE: <number>
REASON: <one line explanation>`, title, description, sourceURL)

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return 0, "", fmt.Errorf("assess tampering: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return 0, "", fmt.Errorf("empty tampering response")
	}

	text, ok := resp.Candidates[0].Content.Parts[0].(genai.Text)
	if !ok {
		return 0, "", fmt.Errorf("unexpected response type")
	}

	// Parse the score and reason from response
	responseText := string(text)
	var score float64
	var reason string
	fmt.Sscanf(responseText, "SCORE: %f", &score)

	// Extract reason
	for _, line := range splitLines(responseText) {
		if len(line) > 8 && line[:8] == "REASON: " {
			reason = line[8:]
			break
		}
	}
	if reason == "" {
		reason = responseText
	}

	return math.Max(0, math.Min(100, score)), reason, nil
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

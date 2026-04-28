package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"cloud.google.com/go/firestore"
	"github.com/deeptrack-ai/backend/internal/domain"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const candidatesCollection = "candidates"

// FirestoreClient wraps the Firestore client for candidate operations.
type FirestoreClient struct {
	client *firestore.Client
}

// firestoreInstance is the package-level singleton.
var firestoreInstance *FirestoreClient

// InitFirestore initialises the Firestore client using the same service
// account credentials from env vars as the Firebase Admin SDK.
func InitFirestore(projectID string) error {
	ctx := context.Background()

	clientEmail := os.Getenv("FIREBASE_CLIENT_EMAIL")
	privateKey := os.Getenv("FIREBASE_PRIVATE_KEY")

	if clientEmail == "" || privateKey == "" {
		return fmt.Errorf("missing FIREBASE_CLIENT_EMAIL or FIREBASE_PRIVATE_KEY for Firestore")
	}

	// Convert literal \n to real newlines (same as firebase/client.go).
	privateKey = strings.ReplaceAll(privateKey, `\n`, "\n")

	sa := map[string]string{
		"type":                        "service_account",
		"project_id":                  projectID,
		"private_key":                 privateKey,
		"client_email":                clientEmail,
		"auth_uri":                    "https://accounts.google.com/o/oauth2/auth",
		"token_uri":                   "https://oauth2.googleapis.com/token",
		"auth_provider_x509_cert_url": "https://www.googleapis.com/oauth2/v1/certs",
	}

	saJSON, err := json.Marshal(sa)
	if err != nil {
		return fmt.Errorf("failed to marshal service account: %w", err)
	}

	client, err := firestore.NewClient(ctx, projectID, option.WithCredentialsJSON(saJSON))
	if err != nil {
		return fmt.Errorf("firestore.NewClient: %w", err)
	}
	firestoreInstance = &FirestoreClient{client: client}
	log.Println("✅ Firestore client initialised")
	return nil
}

// GetFirestore returns the package-level Firestore client.
func GetFirestore() *FirestoreClient {
	return firestoreInstance
}

// Close shuts down the underlying Firestore connection.
func (f *FirestoreClient) Close() error {
	return f.client.Close()
}

// SaveCandidate persists a new candidate document and returns its auto-generated ID.
func (f *FirestoreClient) SaveCandidate(ctx context.Context, c *domain.Candidate) (string, error) {
	ref, _, err := f.client.Collection(candidatesCollection).Add(ctx, c)
	if err != nil {
		return "", fmt.Errorf("firestore add candidate: %w", err)
	}

	// Write the auto-generated ID back into the document.
	_, err = ref.Set(ctx, map[string]interface{}{"id": ref.ID}, firestore.MergeAll)
	if err != nil {
		return "", fmt.Errorf("firestore set id: %w", err)
	}

	c.ID = ref.ID
	return ref.ID, nil
}

// GetCandidate retrieves a candidate by its document ID.
func (f *FirestoreClient) GetCandidate(ctx context.Context, id string) (*domain.Candidate, error) {
	doc, err := f.client.Collection(candidatesCollection).Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("firestore get candidate: %w", err)
	}

	var c domain.Candidate
	if err := doc.DataTo(&c); err != nil {
		return nil, fmt.Errorf("firestore decode candidate: %w", err)
	}
	c.ID = doc.Ref.ID
	return &c, nil
}

// CandidateExistsByURL checks whether a candidate with the given source URL
// already exists. Used for deduplication during crawl ingestion.
func (f *FirestoreClient) CandidateExistsByURL(ctx context.Context, sourceURL string) (bool, error) {
	iter := f.client.Collection(candidatesCollection).
		Where("source_url", "==", sourceURL).
		Limit(1).
		Documents(ctx)
	defer iter.Stop()

	_, err := iter.Next()
	if err == iterator.Done {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("firestore query by url: %w", err)
	}
	return true, nil
}

// ListCandidates returns candidates filtered by optional platform and status.
// Pass empty strings to skip a filter. Results are ordered by created_at desc.
func (f *FirestoreClient) ListCandidates(ctx context.Context, platform, statusFilter string, limit int) ([]domain.Candidate, error) {
	q := f.client.Collection(candidatesCollection).OrderBy("created_at", firestore.Desc)

	if platform != "" {
		q = q.Where("platform", "==", platform)
	}
	if statusFilter != "" {
		q = q.Where("status", "==", statusFilter)
	}
	if limit > 0 {
		q = q.Limit(limit)
	} else {
		q = q.Limit(50) // sensible default
	}

	iter := q.Documents(ctx)
	defer iter.Stop()

	var results []domain.Candidate
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("firestore list candidates: %w", err)
		}

		var c domain.Candidate
		if err := doc.DataTo(&c); err != nil {
			log.Printf("warning: skipping malformed candidate %s: %v", doc.Ref.ID, err)
			continue
		}
		c.ID = doc.Ref.ID
		results = append(results, c)
	}

	return results, nil
}

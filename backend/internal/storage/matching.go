package storage

import (
	"context"
	"fmt"
	"log"

	"cloud.google.com/go/firestore"
	"github.com/deeptrack-ai/backend/internal/domain"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	assetsCollection   = "assets"
	evidenceCollection = "evidence"
)

// ─── Asset operations ────────────────────────────────────────────────────────

// SaveAsset persists a new official reference asset and returns its auto-generated ID.
func (f *FirestoreClient) SaveAsset(ctx context.Context, a *domain.Asset) (string, error) {
	ref, _, err := f.client.Collection(assetsCollection).Add(ctx, a)
	if err != nil {
		return "", fmt.Errorf("firestore add asset: %w", err)
	}
	_, err = ref.Set(ctx, map[string]interface{}{"id": ref.ID}, firestore.MergeAll)
	if err != nil {
		return "", fmt.Errorf("firestore set asset id: %w", err)
	}
	a.ID = ref.ID
	return ref.ID, nil
}

// GetAsset retrieves an asset by its document ID.
func (f *FirestoreClient) GetAsset(ctx context.Context, id string) (*domain.Asset, error) {
	doc, err := f.client.Collection(assetsCollection).Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("firestore get asset: %w", err)
	}
	var a domain.Asset
	if err := doc.DataTo(&a); err != nil {
		return nil, fmt.Errorf("firestore decode asset: %w", err)
	}
	a.ID = doc.Ref.ID
	return &a, nil
}

// ListAssets returns all registered reference assets.
func (f *FirestoreClient) ListAssets(ctx context.Context, limit int) ([]domain.Asset, error) {
	q := f.client.Collection(assetsCollection).OrderBy("created_at", firestore.Desc)
	if limit > 0 {
		q = q.Limit(limit)
	} else {
		q = q.Limit(50)
	}

	iter := q.Documents(ctx)
	defer iter.Stop()

	var results []domain.Asset
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("firestore list assets: %w", err)
		}
		var a domain.Asset
		if err := doc.DataTo(&a); err != nil {
			log.Printf("warning: skipping malformed asset %s: %v", doc.Ref.ID, err)
			continue
		}
		a.ID = doc.Ref.ID
		results = append(results, a)
	}
	return results, nil
}

// ─── Evidence operations ─────────────────────────────────────────────────────

// SaveEvidence persists a new evidence case and returns its auto-generated ID.
func (f *FirestoreClient) SaveEvidence(ctx context.Context, e *domain.Evidence) (string, error) {
	ref, _, err := f.client.Collection(evidenceCollection).Add(ctx, e)
	if err != nil {
		return "", fmt.Errorf("firestore add evidence: %w", err)
	}
	_, err = ref.Set(ctx, map[string]interface{}{"id": ref.ID}, firestore.MergeAll)
	if err != nil {
		return "", fmt.Errorf("firestore set evidence id: %w", err)
	}
	e.ID = ref.ID
	return ref.ID, nil
}

// ListEvidence returns evidence cases filtered by optional status. Pass ""
// to skip the filter.
func (f *FirestoreClient) ListEvidence(ctx context.Context, statusFilter string, limit int) ([]domain.Evidence, error) {
	q := f.client.Collection(evidenceCollection).OrderBy("created_at", firestore.Desc)
	if statusFilter != "" {
		q = q.Where("status", "==", statusFilter)
	}
	if limit > 0 {
		q = q.Limit(limit)
	} else {
		q = q.Limit(50)
	}

	iter := q.Documents(ctx)
	defer iter.Stop()

	var results []domain.Evidence
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("firestore list evidence: %w", err)
		}
		var e domain.Evidence
		if err := doc.DataTo(&e); err != nil {
			log.Printf("warning: skipping malformed evidence %s: %v", doc.Ref.ID, err)
			continue
		}
		e.ID = doc.Ref.ID
		results = append(results, e)
	}
	return results, nil
}

// UpdateEvidenceStatus updates the status field on an evidence document.
func (f *FirestoreClient) UpdateEvidenceStatus(ctx context.Context, id, newStatus string) error {
	_, err := f.client.Collection(evidenceCollection).Doc(id).Update(ctx, []firestore.Update{
		{Path: "status", Value: newStatus},
	})
	if err != nil {
		return fmt.Errorf("firestore update evidence status: %w", err)
	}
	return nil
}

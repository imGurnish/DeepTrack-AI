package firebase

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

// Client wraps the Firebase Auth client.
var Client *auth.Client

// FirestoreClient wraps the Firestore client.
var FirestoreClient *firestore.Client

// Init initialises the Firebase Admin SDK using env-var credentials.
// Call this once at startup before using Client.
func Init() error {
	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	clientEmail := os.Getenv("FIREBASE_CLIENT_EMAIL")
	privateKey := os.Getenv("FIREBASE_PRIVATE_KEY")

	if projectID == "" || clientEmail == "" || privateKey == "" {
		return fmt.Errorf(
			"missing Firebase credentials: set FIREBASE_PROJECT_ID, FIREBASE_CLIENT_EMAIL, FIREBASE_PRIVATE_KEY",
		)
	}

	// .env files store the private key with literal \n sequences.
	// Convert them to real newlines so the PEM parser can read the key.
	privateKey = strings.ReplaceAll(privateKey, `\n`, "\n")

	// Build a service-account JSON payload from the individual env vars.
	// This avoids requiring a credentials file on disk.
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

	opt := option.WithCredentialsJSON(saJSON)
	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		return fmt.Errorf("firebase.NewApp: %w", err)
	}

	Client, err = app.Auth(context.Background())
	if err != nil {
		return fmt.Errorf("app.Auth: %w", err)
	}

	FirestoreClient, err = app.Firestore(context.Background())
	if err != nil {
		return fmt.Errorf("app.Firestore: %w", err)
	}

	return nil
}

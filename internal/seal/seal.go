package seal

import (
	"crypto/rand"
	"errors"
	"fmt"
)

// SealManager implements multi-party authorization using Shamir's Secret Sharing.
// Sensitive operations require a threshold number of keyholders to provide their
// shares before the operation can proceed.
type SealManager struct {
	threshold   int
	totalShares int
}

// Share represents a single keyholder's portion of a sealed secret.
type Share struct {
	Index int
	Data  []byte
}

// SealedData represents data that requires multi-party authorization to access.
type SealedData struct {
	ID             string
	EncryptedData  []byte
	RequiredShares int
	TotalShares    int
	CollectedSeals []Share
}

// NewSealManager creates a seal manager with the given threshold configuration.
// threshold: minimum number of shares needed to reconstruct the secret.
// totalShares: total number of shares distributed to keyholders.
func NewSealManager(threshold, totalShares int) (*SealManager, error) {
	if threshold < 2 {
		return nil, errors.New("threshold must be at least 2")
	}
	if totalShares < threshold {
		return nil, errors.New("totalShares must be >= threshold")
	}
	if totalShares > 255 {
		return nil, errors.New("totalShares must be <= 255")
	}

	return &SealManager{
		threshold:   threshold,
		totalShares: totalShares,
	}, nil
}

// Split takes a secret and splits it into shares using Shamir's Secret Sharing.
// Returns the shares that should be distributed to keyholders.
func (sm *SealManager) Split(secret []byte) ([]Share, error) {
	// TODO: Implement using hashicorp/vault/shamir
	// For now, placeholder that generates random shares
	shares := make([]Share, sm.totalShares)
	for i := 0; i < sm.totalShares; i++ {
		data := make([]byte, len(secret))
		if _, err := rand.Read(data); err != nil {
			return nil, err
		}
		shares[i] = Share{
			Index: i + 1,
			Data:  data,
		}
	}
	return shares, nil
}

// Combine reconstructs the secret from the provided shares.
// At least threshold shares are needed.
func (sm *SealManager) Combine(shares []Share) ([]byte, error) {
	if len(shares) < sm.threshold {
		return nil, fmt.Errorf("need at least %d shares, got %d", sm.threshold, len(shares))
	}
	// TODO: Implement using hashicorp/vault/shamir
	return nil, errors.New("not yet implemented: will use hashicorp/vault/shamir")
}

// Threshold returns the minimum number of shares needed.
func (sm *SealManager) Threshold() int {
	return sm.threshold
}

// TotalShares returns the total number of shares.
func (sm *SealManager) TotalShares() int {
	return sm.totalShares
}

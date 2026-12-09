package entity

import (
	"errors"

	"github.com/google/uuid"
)

// ErrInvalidReviewStatus is returned for a review that neither approves nor
// rejects, or names no application.
var ErrInvalidReviewStatus = errors.New("a review approves or rejects at least one application")

// ApplicationReview is an administrator's decision on applications.
type ApplicationReview struct {
	ApplicationIDs []uuid.UUID
	// Status is "approved" or "rejected".
	Status     string
	ReviewNote *string
}

// Validate accepts approving or rejecting at least one application.
func (r ApplicationReview) Validate() error {
	if len(r.ApplicationIDs) == 0 || (r.Status != "approved" && r.Status != "rejected") {
		return ErrInvalidReviewStatus
	}
	return nil
}

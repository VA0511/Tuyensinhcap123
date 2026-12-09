package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

// reviewApplicationsRequest approves or rejects applications (POST .../applications/bulk-status).
type reviewApplicationsRequest struct {
	ApplicationIDs []string `json:"application_ids"`
	Status         string   `json:"status"`
	ReviewNote     *string  `json:"review_note"`
}

// bindApplicationReview reads a review request. When it returns false the
// 400 reply was already written.
func bindApplicationReview(c echo.Context) (entity.ApplicationReview, bool, error) {
	var request reviewApplicationsRequest
	if err := c.Bind(&request); err != nil || len(request.ApplicationIDs) == 0 {
		return entity.ApplicationReview{}, false, invalidSchoolRequest(c, "At least one application ID is required")
	}
	ids := make([]uuid.UUID, 0, len(request.ApplicationIDs))
	seen := make(map[uuid.UUID]struct{}, len(request.ApplicationIDs))
	for _, value := range request.ApplicationIDs {
		id, err := uuid.Parse(value)
		if err != nil {
			return entity.ApplicationReview{}, false, invalidSchoolRequest(c, "Invalid application ID")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return entity.ApplicationReview{ApplicationIDs: ids, Status: request.Status, ReviewNote: request.ReviewNote}, true, nil
}

// replyApplicationReview writes the result of a review.
func replyApplicationReview(c echo.Context, updated int, err error) error {
	switch {
	case errors.Is(err, entity.ErrInvalidReviewStatus):
		return invalidSchoolRequest(c, "Invalid application status")
	case errors.Is(err, repository.ErrSchoolApplicationNotFound):
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error: "application_not_found", Message: "One or more applications are not in your scope",
		})
	case err != nil:
		log.Printf("Application review failed: %v", err)
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal_error", Message: "Unable to review applications"})
	}
	return c.JSON(http.StatusOK, map[string]int{"updated": updated})
}

func reviewerID(c echo.Context) (uuid.UUID, error) {
	accountID, ok := c.Get("account_id").(uuid.UUID)
	if !ok || accountID == uuid.Nil {
		return uuid.Nil, c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "unauthorized", Message: "Invalid token"})
	}
	return accountID, nil
}

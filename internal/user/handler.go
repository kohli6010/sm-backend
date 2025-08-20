package user

import (
	"encoding/json"
	"net/http"
	"social-media-application-backend/common"
)

// UpdateUser godoc
// @Summary      Update user profile
// @Description  Updates the authenticated user's details using the provided JSON payload
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        payload  body      auth.UpdateUserRequest  true  "Update User Payload"
// @Success      200      {object}  auth.UpdateUserResponse
// @Failure      400      {object}  auth.ErrorResponse
// @Failure      401      {object}  auth.ErrorResponse
// @Failure      500      {object}  auth.ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/update [patch]
func CreatePostRegisterUserEndpoint(svc IUserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := common.GetUserIDFromContext(r.Context())
		if err != nil {
			common.WriteJSONCode(w, http.StatusUnauthorized, common.ErrorResponse{
				Error: "Unauthorized",
			})
			return
		}

		var req UpdateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			common.WriteJSONCode(w, http.StatusBadRequest, common.ErrorResponse{
				Error: "Invalid JSON",
			})
			return
		}

		ctx := r.Context()
		if err := svc.UpdateUser(ctx, userID, req); err != nil {
			common.WriteJSONCode(w, http.StatusInternalServerError, common.ErrorResponse{
				Error: "Internal Server Error",
			})
			return
		}

		common.WriteJSONCode(w, http.StatusOK, UpdateUserResponse{
			Message: "User Updated",
		})
	}
}

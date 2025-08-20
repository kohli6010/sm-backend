package auth

import (
	"encoding/json"
	"errors"
	"net/http"

	"social-media-application-backend/common"
)

// Register 			godoc
// @summary 			Register a new user
// @Description 		Creates a new user using email and password
// @tags				auth
// @Accept 				json
// @Produce				json
// @Param				payload		body		auth.CreateUserRequest	true	"Register Payload"
// @Success				201			{object}	auth.CreateUserResponse
// @Failure      		400      	{object}  	auth.ErrorResponse
// @Failure      		409      	{object}  	auth.ErrorResponse
// @Failure      		500      	{object}  	auth.ErrorResponse
// @Router				/auth/register [post]
func CreatePostRegisterUserEndpoint(svc IAuthService) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			common.WriteJSONCode(w, http.StatusBadRequest, common.ErrorResponse{
				Error: "Invalid JSON",
			})
		}

		ctx := r.Context()
		resp, err := svc.CreateUser(ctx, req)
		if errors.Is(err, ErrEmailAlreadyExists) {
			common.WriteJSONCode(w, http.StatusConflict, common.ErrorResponse{Error: err.Error()})
		} else if err != nil {
			common.WriteJSONCode(w, http.StatusInternalServerError, common.ErrorResponse{
				Error: "Internal Server Error",
			})
		} else {
			common.WriteJSONCode(w, http.StatusCreated, resp)
		}
	}
}

package controllers

import (
	"encoding/json"
	"net/http"

	"example.com/auth-mock/apperrors"
	"example.com/auth-mock/models"
	"example.com/auth-mock/services"
)

// HTTP レスポンス用 JSON 構造体

type AuthenticateResponse struct {
	Code         string `json:"code"`
	Message      string `json:"message,omitempty"`
	AccessToken  string `json:"access_token,omitempty"`
	TokenType    string `json:"token_type,omitempty"`
	ExpiresIn    int64  `json:"expire_in,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	IDToken      string `json:"id_token,omitempty"`
}

type TokenVerifyResponse struct {
	AuthResult string `json:"auth_result"`
	UserID     string `json:"user_id,omitempty"`
}

type AuthController struct {
	service *services.AuthService
}

func NewAuthController(svc *services.AuthService) *AuthController {
	return &AuthController{service: svc}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// /auth/authenticate ハンドラ

func (c *AuthController) Authenticate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, AuthenticateResponse{
			Code:    "method_not_allowed",
			Message: "only POST is allowed",
		})
		return
	}

	var req models.AuthenticateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, AuthenticateResponse{
			Code:    string(apperrors.ErrorInvalidRequest),
			Message: "invalid json format",
		})
		return
	}

	authHeader := r.Header.Get("Authorization")

	result, err := c.service.Authenticate(r.Context(), authHeader, req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			switch appErr.Code {
			case apperrors.ErrorInvalidClient:
				writeJSON(w, http.StatusUnauthorized, AuthenticateResponse{
					Code:    string(appErr.Code),
					Message: appErr.Message,
				})
			case apperrors.ErrorInvalidRequest:
				writeJSON(w, http.StatusBadRequest, AuthenticateResponse{
					Code:    string(appErr.Code),
					Message: appErr.Message,
				})
			case apperrors.ErrorInvalidGrant:
				writeJSON(w, http.StatusUnauthorized, AuthenticateResponse{
					Code:    string(appErr.Code),
					Message: appErr.Message,
				})
			default:
				writeJSON(w, http.StatusInternalServerError, AuthenticateResponse{
					Code:    string(appErr.Code),
					Message: appErr.Message,
				})
			}
			return
		}

		// 想定外エラー
		writeJSON(w, http.StatusInternalServerError, AuthenticateResponse{
			Code:    string(apperrors.ErrorServerError),
			Message: "internal server error",
		})
		return
	}

	// 成功
	writeJSON(w, http.StatusOK, AuthenticateResponse{
		Code:         result.Code,
		AccessToken:  result.AccessToken,
		TokenType:    result.TokenType,
		ExpiresIn:    result.ExpiresIn,
		RefreshToken: result.RefreshToken,
		IDToken:      result.IDToken,
	})
}

func (c *AuthController) TokenVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"code":    "method_not_allowed",
			"message": "only POST is allowed",
		})
		return
	}

	var req models.TokenVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"code":    string(apperrors.ErrorInvalidRequest),
			"message": "invalid json format",
		})
		return
	}

	authHeader := r.Header.Get("Authorization")

	result, err := c.service.VerifyAccessToken(r.Context(), authHeader, req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			switch appErr.Code {
			case apperrors.ErrorInvalidClient:
				writeJSON(w, http.StatusUnauthorized, map[string]string{
					"code":    string(appErr.Code),
					"message": appErr.Message,
				})
			case apperrors.ErrorInvalidRequest:
				writeJSON(w, http.StatusBadRequest, map[string]string{
					"code":    string(appErr.Code),
					"message": appErr.Message,
				})
			default:
				writeJSON(w, http.StatusInternalServerError, map[string]string{
					"code":    string(appErr.Code),
					"message": appErr.Message,
				})
			}
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"code":    string(apperrors.ErrorServerError),
			"message": "internal server error",
		})
		return
	}

	// 検証結果は HTTP 200 で返す
	writeJSON(w, http.StatusOK, TokenVerifyResponse{
		AuthResult: result.AuthResult,
		UserID:     result.UserID,
	})
}

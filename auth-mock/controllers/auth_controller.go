package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"auth-mock/apperrors"
	"auth-mock/models"
	"auth-mock/services"
)

// HTTP レスポンス用 JSON 構造体

type AuthenticateResponse struct {
	Code         string `json:"code"`
	Message      string `json:"message,omitempty"`
	AccessToken  string `json:"access_token,omitempty"`
	TokenType    string `json:"token_type,omitempty"`
	ExpiresIn    int64  `json:"expires_in,omitempty"`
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

// Gin 用 /authapi/auth/authenticate ハンドラ
func (c *AuthController) Authenticate(ctx *gin.Context) {
	// Gin ではメソッドごとにルーティングしているので、
	// 基本的にここに来る時点で POST であることが担保されています。

	// 1. JSON ボディを構造体にバインド
	var req models.AuthenticateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, AuthenticateResponse{
			Code:    string(apperrors.ErrorInvalidRequest),
			Message: "invalid json format",
		})
		return
	}

	// 2. Authorization ヘッダ取得（Basic 認証用）
	authHeader := ctx.GetHeader("Authorization")

	// 3. サービス層に認証処理を委譲
	result, err := c.service.Authenticate(ctx.Request.Context(), authHeader, req)
	if err != nil {
		// アプリケーションエラーの場合はコードによって HTTP ステータスを分岐
		if appErr, ok := err.(*apperrors.AppError); ok {
			switch appErr.Code {
			case apperrors.ErrorInvalidClient:
				ctx.JSON(http.StatusUnauthorized, AuthenticateResponse{
					Code:    string(appErr.Code),
					Message: appErr.Message,
				})
			case apperrors.ErrorInvalidRequest:
				ctx.JSON(http.StatusBadRequest, AuthenticateResponse{
					Code:    string(appErr.Code),
					Message: appErr.Message,
				})
			case apperrors.ErrorInvalidGrant:
				ctx.JSON(http.StatusUnauthorized, AuthenticateResponse{
					Code:    string(appErr.Code),
					Message: appErr.Message,
				})
			default:
				ctx.JSON(http.StatusInternalServerError, AuthenticateResponse{
					Code:    string(appErr.Code),
					Message: appErr.Message,
				})
			}
			return
		}

		// 想定外エラー
		ctx.JSON(http.StatusInternalServerError, AuthenticateResponse{
			Code:    string(apperrors.ErrorServerError),
			Message: "internal server error",
		})
		return
	}

	// 4. 成功レスポンス
	ctx.JSON(http.StatusOK, AuthenticateResponse{
		Code:         result.Code,
		AccessToken:  result.AccessToken,
		TokenType:    result.TokenType,
		ExpiresIn:    result.ExpiresIn,
		RefreshToken: result.RefreshToken,
		IDToken:      result.IDToken,
	})
}

// POST /auth/refreshtoken/refresh
func (c *AuthController) RefreshToken(ctx *gin.Context) {
	var req models.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, AuthenticateResponse{
			Code:    string(apperrors.ErrorInvalidRequest),
			Message: "invalid json format",
		})
		return
	}

	authHeader := ctx.GetHeader("Authorization")
	result, err := c.service.RefreshToken(ctx.Request.Context(), authHeader, req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			switch appErr.Code {
			case apperrors.ErrorInvalidClient:
				ctx.JSON(http.StatusUnauthorized, AuthenticateResponse{Code: string(appErr.Code), Message: appErr.Message})
			case apperrors.ErrorInvalidRequest:
				ctx.JSON(http.StatusBadRequest, AuthenticateResponse{Code: string(appErr.Code), Message: appErr.Message})
			case apperrors.ErrorInvalidGrant:
				ctx.JSON(http.StatusBadRequest, AuthenticateResponse{Code: string(appErr.Code), Message: appErr.Message})
			default:
				ctx.JSON(http.StatusInternalServerError, AuthenticateResponse{Code: string(appErr.Code), Message: appErr.Message})
			}
			return
		}
		ctx.JSON(http.StatusInternalServerError, AuthenticateResponse{Code: string(apperrors.ErrorServerError), Message: "internal error"})
		return
	}

	ctx.JSON(http.StatusOK, AuthenticateResponse{
		Code:         result.Code,
		AccessToken:  result.AccessToken,
		TokenType:    result.TokenType,
		ExpiresIn:    result.ExpiresIn,
		RefreshToken: result.RefreshToken,
	})
}

// POST /auth/token/verify
func (c *AuthController) TokenVerify(ctx *gin.Context) {
	var req models.TokenVerifyRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, TokenVerifyResponse{
			AuthResult: string(apperrors.ErrorInvalidRequest),
		})
		return
	}

	authHeader := ctx.GetHeader("Authorization")

	result, err := c.service.VerifyToken(ctx.Request.Context(), authHeader, req)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			switch appErr.Code {
			case apperrors.ErrorInvalidClient:
				ctx.JSON(http.StatusUnauthorized, TokenVerifyResponse{
					AuthResult: string(appErr.Code),
				})
			case apperrors.ErrorInvalidRequest:
				ctx.JSON(http.StatusBadRequest, TokenVerifyResponse{
					AuthResult: string(appErr.Code),
				})
			default:
				ctx.JSON(http.StatusInternalServerError, TokenVerifyResponse{
					AuthResult: string(appErr.Code),
				})
			}
			return
		}

		ctx.JSON(http.StatusInternalServerError, TokenVerifyResponse{
			AuthResult: string(apperrors.ErrorServerError),
		})
		return
	}

	// 検証結果は HTTP 200 + auth_result で返す
	ctx.JSON(http.StatusOK, TokenVerifyResponse{
		AuthResult: result.AuthResult,
		UserID:     result.UserID, // "OK" で authorization_info = "user_id" の時だけセットされている想定
	})
}

package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"auth-mock/apperrors"
	"auth-mock/models"
	"auth-mock/services"
)

type OneTimeTokenIssueResponse struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
	Token   string `json:"token,omitempty"`
	Expire  int64  `json:"expire,omitempty"`
}

type OneTimeTokenAuthResponse struct {
	Code         string `json:"code,omitempty"`
	Message      string `json:"message,omitempty"`
	AccessToken  string `json:"access_token,omitempty"`
	TokenType    string `json:"token_type,omitempty"`
	ExpireIn     int64  `json:"expire_in,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	IDToken      string `json:"id_token,omitempty"`
}

type OneTimeTokenController struct {
	service *services.OneTimeTokenService
}

func NewOneTimeTokenController(svc *services.OneTimeTokenService) *OneTimeTokenController {
	return &OneTimeTokenController{service: svc}
}

// POST /auth/onetimetoken/issue
func (c *OneTimeTokenController) Issue(ctx *gin.Context) {
	var req models.OneTimeTokenIssueRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, OneTimeTokenIssueResponse{
			Code: string(apperrors.ErrorInvalidRequest), Message: "invalid json",
		})
		return
	}

	authHeader := ctx.GetHeader("Authorization")
	result, err := c.service.Issue(ctx.Request.Context(), authHeader, req)
	if err != nil {
		c.handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, OneTimeTokenIssueResponse{Token: result.Token, Expire: result.Expire})
}

// POST /auth/onetimetoken/authenticate
func (c *OneTimeTokenController) Authenticate(ctx *gin.Context) {
	var req models.OneTimeTokenAuthRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, OneTimeTokenAuthResponse{
			Code: string(apperrors.ErrorInvalidRequest), Message: "invalid json",
		})
		return
	}

	authHeader := ctx.GetHeader("Authorization")
	result, err := c.service.Authenticate(ctx.Request.Context(), authHeader, req)
	if err != nil {
		c.handleAuthError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, OneTimeTokenAuthResponse{
		AccessToken:  result.AccessToken,
		TokenType:    result.TokenType,
		ExpireIn:     result.ExpiresIn,
		RefreshToken: result.RefreshToken,
		IDToken:      result.IDToken,
	})
}

func (c *OneTimeTokenController) handleError(ctx *gin.Context, err error) {
	if appErr, ok := err.(*apperrors.AppError); ok {
		switch appErr.Code {
		case apperrors.ErrorInvalidClient:
			ctx.JSON(http.StatusUnauthorized, OneTimeTokenIssueResponse{Code: string(appErr.Code), Message: appErr.Message})
		case apperrors.ErrorAccessDenied:
			ctx.JSON(http.StatusForbidden, OneTimeTokenIssueResponse{Code: string(appErr.Code), Message: appErr.Message})
		case apperrors.ErrorInvalidRequest:
			ctx.JSON(http.StatusBadRequest, OneTimeTokenIssueResponse{Code: string(appErr.Code), Message: appErr.Message})
		default:
			ctx.JSON(http.StatusInternalServerError, OneTimeTokenIssueResponse{Code: string(appErr.Code), Message: appErr.Message})
		}
		return
	}
	ctx.JSON(http.StatusInternalServerError, OneTimeTokenIssueResponse{Code: string(apperrors.ErrorServerError), Message: "internal error"})
}

func (c *OneTimeTokenController) handleAuthError(ctx *gin.Context, err error) {
	if appErr, ok := err.(*apperrors.AppError); ok {
		switch appErr.Code {
		case apperrors.ErrorInvalidClient:
			ctx.JSON(http.StatusUnauthorized, OneTimeTokenAuthResponse{Code: string(appErr.Code), Message: appErr.Message})
		case apperrors.ErrorInvalidRequest, apperrors.ErrorIncorrectCredential, apperrors.ErrorCredentialExpired:
			ctx.JSON(http.StatusBadRequest, OneTimeTokenAuthResponse{Code: string(appErr.Code), Message: appErr.Message})
		default:
			ctx.JSON(http.StatusInternalServerError, OneTimeTokenAuthResponse{Code: string(appErr.Code), Message: appErr.Message})
		}
		return
	}
	ctx.JSON(http.StatusInternalServerError, OneTimeTokenAuthResponse{Code: string(apperrors.ErrorServerError), Message: "internal error"})
}

package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"auth-mock/apperrors"
	"auth-mock/services"
)

// レスポンス JSON
type AccountResponse struct {
	Code    string `json:"code"`
	Message string `json:"message,omitempty"`

	UserID               string `json:"userId,omitempty"`
	KaiinNo              string `json:"kaiinNo,omitempty"`
	UserName             string `json:"userName,omitempty"`
	UserNameKana         string `json:"userNamekana,omitempty"`
	MailAddress          string `json:"mailAddress,omitempty"`
	KeitaiMailAddress    string `json:"keitaiMailAddress,omitempty"`
	Role                 string `json:"role,omitempty"`
	Validity             string `json:"validity,omitempty"`
	VersionNo            int    `json:"versionNo,omitempty"`
	LastPasswordUpdateTS string `json:"lastPasswordUpdateTimestamp,omitempty"`
	DeleteTimestamp      string `json:"deleteTimestamp,omitempty"`
}

type AccountController struct {
	service *services.AccountService
}

func NewAccountController(svc *services.AccountService) *AccountController {
	return &AccountController{service: svc}
}

// GET /authapi/account/:id
func (c *AccountController) GetByID(ctx *gin.Context) {
	id := ctx.Param("id")
	authHeader := ctx.GetHeader("Authorization")

	account, err := c.service.GetAccountByID(ctx.Request.Context(), authHeader, id)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok {
			switch appErr.Code {
			case apperrors.ErrorInvalidClient:
				ctx.JSON(http.StatusUnauthorized, AccountResponse{
					Code:    string(appErr.Code),
					Message: appErr.Message,
				})
			case apperrors.ErrorInvalidRequest:
				ctx.JSON(http.StatusBadRequest, AccountResponse{
					Code:    string(appErr.Code),
					Message: appErr.Message,
				})
			case apperrors.ErrorNotFound:
				ctx.JSON(http.StatusNotFound, AccountResponse{
					Code:    string(appErr.Code),
					Message: appErr.Message,
				})
			default:
				ctx.JSON(http.StatusInternalServerError, AccountResponse{
					Code:    string(appErr.Code),
					Message: appErr.Message,
				})
			}
			return
		}

		// 想定外エラー
		ctx.JSON(http.StatusInternalServerError, AccountResponse{
			Code:    string(apperrors.ErrorServerError),
			Message: "internal server error",
		})
		return
	}

	// 成功
	ctx.JSON(http.StatusOK, AccountResponse{
		Code:                 "success",
		UserID:               account.UserID,
		KaiinNo:              account.KaiinNo,
		UserName:             account.UserName,
		UserNameKana:         account.UserNameKana,
		MailAddress:          account.MailAddress,
		KeitaiMailAddress:    account.KeitaiMailAddress,
		Role:                 account.Role,
		Validity:             account.Validity,
		VersionNo:            account.VersionNo,
		LastPasswordUpdateTS: account.LastPasswordUpdateTS,
		DeleteTimestamp:      account.DeleteTimestamp,
	})
}

package handlers

import (
	"Amori/UserService/internal/services"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	user *services.UserService
}

type ShowUserInfoRequest struct {
	Id string `form:"id"`
}

type ShowUserInfoResponse struct {
	Email            string `json:"email"`
	Name             string `json:"name"`
	Surname          string `json:"surname"`
	PhoneNumber      string `json:"phone_number"`
	TelegramUsername string `json:"telegram_username"`
	Address          string `json:"address"`
}

type EditUserInfoRequest struct {
	Name             string `json:"name"`
	Surname          string `json:"surname"`
	PhoneNumber      string `json:"phone_number"`
	TelegramUsername string `json:"telegram_username"`
	Address          string `json:"address"`
}

type EditUserInfoRespose struct {
	Name             string `json:"name"`
	Surname          string `json:"surname"`
	PhoneNumber      string `json:"phone_number"`
	TelegramUsername string `json:"telegram_username"`
	Address          string `json:"address"`
}

func NewUserHandler(user *services.UserService) *UserHandler {
	return &UserHandler{user: user}
}

func (h *UserHandler) ShowUserInfo(c *gin.Context) {

	userId := c.GetHeader("UserIDValid")

	res, err := h.user.ShowUserInfo(c.Request.Context(), services.UserInfoInput{
		UserId: userId,
	})

	if err != nil {
		log.Println("show user error:", err)

		switch {
		case errors.Is(err, services.ErrInvalidUserId):
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		case errors.Is(err, services.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusOK, ShowUserInfoResponse{
		Email:            res.Email,
		Name:             res.Name,
		Surname:          res.Surname,
		PhoneNumber:      res.PhoneNumber,
		TelegramUsername: res.TelegramUsername,
		Address:          res.Address,
	})
}

func (h *UserHandler) EditUserInfo(c *gin.Context) {
	var req EditUserInfoRequest

	userId := c.GetHeader("UserIDValid")

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("bind error:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}

	res, err := h.user.EditUserInfo(c.Request.Context(), userId, services.EditUserInput{
		Name:             req.Name,
		Surname:          req.Surname,
		PhoneNumber:      req.PhoneNumber,
		TelegramUsername: req.TelegramUsername,
		Address:          req.Address,
	})

	if err != nil {
		log.Println("edit user error:", err)

		if errors.Is(err, services.ErrInvalidUserId) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}

		return
	}

	c.JSON(http.StatusOK, EditUserInfoRespose{
		Name:             res.Name,
		Surname:          res.Surname,
		PhoneNumber:      res.PhoneNumber,
		TelegramUsername: res.TelegramUsername,
		Address:          res.Address,
	})
}

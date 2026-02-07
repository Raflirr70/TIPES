package handler

import (
	"net/http"
	models "tipes/internal/model"
	"tipes/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service service.AuthService
}

func NewAuthHandler(service service.AuthService) AuthHandler {
	return AuthHandler{service}
}
func (h *AuthHandler) Register(c *gin.Context) {
	var user models.User

	user.Name = c.PostForm("name")
	user.Email = c.PostForm("email")
	user.NoTelephone = c.PostForm("noTelephone")
	user.Password = c.PostForm("password")
	user.IsActive = false

	isNew, err := h.service.CheckNewUser(user.Email, user.NoTelephone)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !isNew {
		c.JSON(http.StatusConflict, gin.H{"error": "Email atau nomor telepon sudah digunakan"})
		return
	}

	if err := h.service.Register(user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"messege": "Register Berhasil"})
}

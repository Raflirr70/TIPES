package handler

import (
	"net/http"
	models "tipes/internal/model"
	"tipes/internal/service"
	"tipes/pkg/utils"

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

func (h *AuthHandler) Login(c *gin.Context) {
	identifier := c.PostForm("identifier")
	password := c.PostForm("password")

	// print("email : ", email, "dan password : ", password)

	if identifier == "" || password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"messege": "Masukan email/no telephone dan password"})
		return
	}

	//manggil print

	user, err := h.service.Login(identifier, password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := utils.GenerateJWT(user.UserID, user.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login berhasil",
		"token":   token,
		// "user": gin.H{
		// 	"id":          user.UserID,
		// 	"name":        user.Name,
		// 	"email":       user.Email,
		// 	"noTelephone": user.NoTelephone,
		// },
	})

}

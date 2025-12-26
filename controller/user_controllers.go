package controller

import (
	"log"
	"net/http"
	"rest-api/config"
	"rest-api/models"

	"github.com/gin-gonic/gin"
)

func GetUser(c *gin.Context) {
	var user []models.User

	config.DB.Find(&user)

	c.JSON(http.StatusOK, gin.H{
		"data": user,
	})
}
func GetUserById(c *gin.Context) {
	var user models.User

	id := c.Param("id")

	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(400, gin.H{
			"message": "User tidak ditemukan!",
		})
		return
	}

	c.JSON(200, gin.H{
		"user": user,
	})
}

func CreateUser(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{
			"message": "Format data tidak valid",
		})
		return
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(400, gin.H{
			"message": "Gagal menambahkan User",
		})
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil menambahkan user",
		"data":    user,
	})
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var user models.User

	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(400, gin.H{
			"message": "User tidak ada!",
		})
		return
	}

	c.ShouldBindJSON(&user)
	config.DB.Save(&user)
	c.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil mengubah user!",
		"data":    user,
	})
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	var user models.User

	if err := config.DB.First(&user, id).Error; err != nil {
		log.Fatal("User tidak ada!")
	}

	c.ShouldBindJSON(&user)

	config.DB.Delete(&user)
	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil menghapus user!",
		"data":    user,
	})
}

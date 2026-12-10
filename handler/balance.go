package handler

import (
	"errors"
	"net/http"

	"github.com/AdarshGT33/Sysdes_playbook/database"
	"github.com/AdarshGT33/Sysdes_playbook/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CheckBalance(c *gin.Context) {
	/* checks
	1. if user is empty
	2. if request is empty, if not
	3. get requested data from db
	4. check the condition
	5. send json depending upon the condition
	*/
	var user models.User

	// if err := c.ShouldBindJSON(&user); err != nil {
	// 	panic(err)
	// }

	// fmt.Printf("Received struct: %+v\n", user)
	// fmt.Printf("Account number: %d\n", user.AccountNumber)

	if err := c.BindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Bad request from user",
			"Error":   err.Error(),
		})
		return
	}

	if user.Username == "" || user.AccountNumber == uint(0) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Please fill all the required fields"})
		return
	}

	var userFound models.User

	result := database.DB.Where(
		"accountnumber = ? AND username = ?",
		user.AccountNumber,
		user.Username,
	).First(&userFound)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"Error": "User does not exist",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"Error": "Database error",
		})
		return
	}

	if userFound.Balance < int(user.Limit) {
		c.JSON(http.StatusOK, gin.H{
			"Balance": userFound.Balance,
			"message": "Your account is below limit.\n Please make sure to keep your balance above limit to avoid penalty charges.",
		})
		return
	} else if userFound.Balance == int(user.Limit) {
		c.JSON(http.StatusOK, gin.H{
			"Balance": userFound.Balance,
			"message": "Your account is at the limit.",
		})
		return
	} else {
		c.JSON(http.StatusOK, gin.H{
			"Balance": userFound.Balance,
			"message": "Your account is above it's limit.",
		})
	}
}

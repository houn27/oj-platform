package service

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"oj.com/dto"
	"oj.com/models"
)

// GetCategoryList
// @Summary get all category
// @Param page query int false "page"
// @Param size query int false "size"
// @Param keyword query string false "keyword"
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /category-list [get]
func GetCategoryList(c *gin.Context) {
	var params dto.GetCategoryDto
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}
	categoryList, categoryNum, err := models.GetCategoryList(params.Page, params.Size, params.Keyword)
	if err != nil {
		log.Println("GetCategoryList Error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": "Get Categroy List Error: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": gin.H{"count": categoryNum, "list": categoryList}})
}

// CreateCategory
// @Summary create a new category
// @Accept json
// @Param body body CreateCategoryDTO true “create category request body”
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /create-category [post]
func CreateCategory(c *gin.Context) {
	var params dto.CreateCategoryDTO
	if err := c.ShouldBindJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}
	existCategory, err := models.GetCategoryByName(params.Name)
	if existCategory != nil && err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusConflict, gin.H{"code": -1, "msg": fmt.Sprintf("existing category with name: %v", params.Name)})
		return
	}

	newCategory, err := models.CreateCategory(params.Name, params.ParentID)
	if err != nil {
		log.Println("CreateCategory Error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": fmt.Sprintf("create category error: %v", err.Error())})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "data": newCategory})
}

// ModifyCategory
// @Summary Modify a existing category
// @Accept json
// @Param body body ModifyCategoryDTO true modify category request body”
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /modify-category/:id [put]
func ModifyCategory(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}
	var params dto.ModifyCategoryDTO
	if err := c.ShouldBindBodyWithJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}
	newCategory := models.Category{
		Name:     params.Name,
		ParentID: params.ParentID,
	}
	tx := models.DB.Model(new(models.Category)).Where("id=?", id).Updates(&newCategory)
	err := tx.Error
	if err != nil {
		log.Println("ModifyCategory Error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": fmt.Sprintf("modify category error: %v", err.Error())})
		return
	} else if tx.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"code": -1, "msg": "category not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "data": "update successfully"})
}

// DeleteCategory
// @Summary Delete a category
// @Accept json
// @Param body body DeleteCategoryDTO true modify delete request body”
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /delete-category/:id [delete]
func DeleteCategory(c *gin.Context) {
	// verify request params
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}

	// check if any problem related to the category
	var categoryNum int64
	err = models.DB.Model(new(models.ProblemCategory)).Where("category_id=?", id).Count(&categoryNum).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": fmt.Sprintf("get related problem error: %v", err.Error())})
		return
	}
	if categoryNum > 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": "cannot delete as there are related problems"})
		return
	}

	//delete
	err = models.DB.Where("id=?", id).Delete(new(models.Category)).Error
	if err != nil {
		log.Println("DeleteCategory Error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": fmt.Sprintf("delete category error: %v", err.Error())})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": "delete successfully"})
}

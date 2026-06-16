package service

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"oj.com/dto"
	"oj.com/models"
)

// GetTestCaseList
// @Summary list test cases belongs to a problem
// @Param problem-id query int false "id"
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /testcase-list [get]
func GetTestCaseList(c *gin.Context) {
	var params dto.GetTestcaseListDto
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}
	testcase, testcaseNum, err := models.GetTestcaseList(params.Page, params.Size, params.ProblemID)
	if err != nil {
		log.Println("GetTestcaseList error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": fmt.Sprintf("get test case error: %s", err.Error())})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": gin.H{"count": testcaseNum, "list": testcase}})

}

// CreateTestCase
// @Summary Create a new testcase
// @Accept json
// @Param body body CreateTestCaseDTO true "create" testcase request body”
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /testcase/:id [post]
func CreateTestCase(c *gin.Context) {
	var params dto.CreateTestcaseDTO
	if err := c.ShouldBindBodyWithJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}
	_, err := models.GetProblemById(params.ProblemID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": "problem not found"})
		return
	}
	testcase, err := models.CreateTestCase(params)
	if err != nil {
		log.Println("CreateTestCase error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": fmt.Sprintf("CreateTestCase error:%s", err.Error())})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": testcase})

}

// UpdateTestCase
// @Summary Update a new testcase
// @Accept json
// @Param body body UpdateTestCaseDTO true “update testcase request body”
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /testcase/:id [put]
func UpdateTestCase(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	var params dto.UpdateTestcaseDTO
	if err = c.ShouldBindBodyWithJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}

	// check if test case not exit
	_, err = models.GetTestCaseById(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": "testcase not found"})
		return
	}

	err = models.UpdateTestCase(id, params)
	if err != nil {
		log.Println("UpdateTestCase error:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": fmt.Sprintf("UpdateTestCase error:%s", err.Error())})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": "update successfully"})
}

// DelTestCase
// @Summary Delete a new testcase
// @Accept json
// @Param body body DelTestCaseDTO true “delete testcase request body”
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /testcase [del]
func DelTestCase(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}
	err = models.DelTestCase(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": fmt.Sprintf("DelTestCase error: %s", err.Error())})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "delete successfully"})
}

package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"oj.com/dto"
	"oj.com/models"
)

// GetProblemList
// @Summary get all problems
// @Param page query int false "page"
// @Param size query int false "size"
// @Param keyword query string false "keyword"
// @Param category_id query int false "category_id"
// @Success 200 {string} json {"code":200,"data":""}
// @Router /problems [get]
func GetProblemList(c *gin.Context) {
	var params dto.ProblemListDTO
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}

	problemList, problemNum, err := models.GetProblemList(params.Page, params.Size, params.CategoryId, params.Keyword)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "Get Problem List Error: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": gin.H{"list": problemList, "count": problemNum}})
}

// GetProblemDetail
// @Summary get detail of a problem
// @Param id query int false "id"
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /problem-detail [get]
func GetProblemDetail(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}
	problem, err := models.GetProblemById(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "problem not found"})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "Get Problem Detail Error: " + err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": problem})
}

// CreateProblem
// @Summary create a new problem
// @Accept json
// @Param body body CreateProblemDTO true “create problem request body”
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /create-problem [post]
func CreateProblem(c *gin.Context) {
	var params dto.CreateProblemDTO
	if err := c.ShouldBindBodyWithJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}

	newProblem := &models.Problem{
		Title:      params.Title,
		Content:    params.Content,
		MaxMem:     params.MaxMem,
		MaxRuntime: params.MaxRuntime,
	}

	// transaction: create problem with its associated category and test cases
	err := models.DB.Transaction(func(tx *gorm.DB) error {

		// save problem to get the id
		if err := tx.Create(newProblem).Error; err != nil {
			return err
		}

		//resolve problem_category list
		categoryList := make([]*models.ProblemCategory, 0)
		for _, categoryId := range params.CategoryIds {
			categoryList = append(categoryList, &models.ProblemCategory{
				ProblemID:  newProblem.ID,
				CategoryID: categoryId,
			})
		}
		if err := tx.Create(categoryList).Error; err != nil {
			return err
		}

		//resolve test cases
		testCaseList := make([]*models.TestCase, 0)
		for _, testCase := range params.TestCases {
			//resolve json string as map
			testMap := make(map[string]string)
			if err := json.Unmarshal([]byte(testCase), &testMap); err != nil {
				return err
			}

			if _, ok := testMap["input"]; !ok {
				return fmt.Errorf("lack of input in test cases: %v", testCase)
			}

			if _, ok := testMap["output"]; !ok {
				return fmt.Errorf("lack of output in test cases: %v", testCase)
			}

			//transfer into Testcase object
			testCaseList = append(testCaseList, &models.TestCase{
				ProblemID: newProblem.ID,
				Input:     testMap["input"],
				Output:    testMap["output"],
			})
		}
		if err := tx.Create(testCaseList).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": fmt.Sprintf("create problem error: %v", err.Error())})
		return
	}

	//save problem for category and test case
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": newProblem})
}

package service

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"oj.com/dto"
	"oj.com/helper"
	"oj.com/models"
)

// CreateSubmit
// @Summary create a new submit
// @Accept json
// @Param body body CreateSubmitDTO true “create submit request body”
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /submit [post]
func CreateSubmit(c *gin.Context) {
	var params dto.CreateSubmitDTO
	if err := c.ShouldBindBodyWithJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}
	// save code
	codePath, err := helper.SaveCode([]byte(params.Code))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "save code: " + err.Error()})
		return
	}

	// get problem
	problem, err := models.GetProblemTestById(strconv.FormatUint(params.ProblemID, 10))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "problem not found"})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "Get Problem Detail Error: " + err.Error()})
		}
		return
	}
	// verify import package
	isValid, err := helper.CheckGoCodeValid(codePath)
	if err != nil || !isValid {
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": fmt.Sprintf("read code at %v with error: %v", codePath, err)})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "code check error"})
		}

		return
	}

	var submit models.Submit
	// run the code with test cases
	WA := make(chan string, 1) // wrong answer
	OOM := make(chan int, 1)   // out of Memory
	CE := make(chan int, 1)    // run code command error
	AC := make(chan int, 1)    // accepted
	EC := make(chan error, 1)  // error occour when code running
	for _, testCase := range problem.TestCase {
		go helper.RunCode(codePath, problem, testCase, WA, OOM, CE, AC, EC)
	}

	var msg string
	select {
	case output := <-WA:
		msg = strings.TrimSuffix(output, "\n")
		submit.Status = 2
	case <-OOM:
		msg = "out of Memory"
		submit.Status = 4
	case <-CE:
		msg = "compliance error"
		submit.Status = 5
	case err := <-EC:
		msg = err.Error()
		submit.Status = 6
	case <-AC:
		msg = "accepted answer"
		submit.Status = 1
	case <-time.After(time.Millisecond * time.Duration(problem.MaxRuntime)):
		msg = "exceed maximum runtime"
		submit.Status = 3
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"status": submit.Status,
			"msg":    msg,
		},
	})
}

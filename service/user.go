package service

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"gorm.io/gorm"
	"oj.com/dto"
	"oj.com/helper"
	"oj.com/models"
)

// GetUserDetail
// @Summary get information of a user
// @Param id query int false "id"
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /user-detail [get]
func GetUserDetail(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}
	user, err := models.GetUserById(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "user not found"})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "Get User Detail by ID: " + id + ", Error " + err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": user})
}

// GetUserSubmit
// @Summary get submits of a problem from a user
// @Param page query int false "page"
// @Param size query int false "size"
// @Param user_id query int false "user_id"
// @Param problem_id query int false "problem_id"
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /submit-list [get]
func GetUserSubmit(c *gin.Context) {
	var params dto.SubmitListDTO
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}

	submit_list, err := models.GetSubmitsByUser(params.Page, params.Size, params.UserId, params.ProblemId, params.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": fmt.Sprintf("Get Submit List by User ID: %v, problem ID: %v, error: %v. ", params.UserId, params.ProblemId, err.Error())})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": submit_list})
}

const oauthStateCookie = "gh_oauth_state"

var githubOAuthConfig = &oauth2.Config{
	ClientID:     "",                                           // os.Getenv("GITHUB_CLIENT_ID")
	ClientSecret: "",                                           // os.Getenv("GITHUB_CLIENT_SECRET")
	RedirectURL:  "http://localhost:8080/oath/github/callback", //os.Getenv("OAUTH_REDIRECT_URI")
	Scopes:       []string{"read:user", "user:email"},
	Endpoint:     github.Endpoint,
}

// Login
// @Summary log in user with authentication from Github
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /log-in [post]
func Login(c *gin.Context) {
	c.SetCookie(oauthStateCookie, "abc", 300, "/", "", false, true)
	authURL := githubOAuthConfig.AuthCodeURL(
		"abc",
		// optional：
		// oauth2.AccessTypeOnline,
		oauth2.SetAuthURLParam("allow_signup", "false"),
	)
	c.Redirect(http.StatusFound, authURL)
}

// OathCallBack
// @Summary get log in user info with code from Github
// @Param code query string false "code"
// @Param status query string false "status"
// @Success 200 {string} json {"code":200,"msg":"","data":""}
// @Router /oath/github/callback [post]
func OathCallback(c *gin.Context) {

	var params dto.GithubTokenDTO
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}
	expected, err := c.Cookie(oauthStateCookie)
	fmt.Println(expected, params.State)
	if err != nil || params.State != expected {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "Cookie verification failed"})
		return
	}

	// get access token by code
	ctx, cancel := context.WithTimeout(c, 10*time.Second)
	defer cancel()

	tok, err := githubOAuthConfig.Exchange(ctx, params.Code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "fail to get token from github"})
		return
	}

	// get user info by access token
	ghUser, err := helper.FetchGithubUser(ctx, tok.AccessToken)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "fail to user info from github"})
		return
	}
	// ghUser sample: {"id":21981155,"login":"houn27","name":"Ron","avatar_url":"https://avatars.githubusercontent.com/u/21981155?v=4","html_url":"https://github.com/houn27","email":"849957572@qq.com"}
	user, err := models.GetUserById(string(ghUser.ID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": fmt.Sprintf("Get user by User ID: %v, error: %v. ", ghUser.ID, err.Error())})
		return
	} else if user == nil { // store user in DB when first time log in
		data := &models.User{
			GithubID:  uint64(ghUser.ID),
			GithubURL: ghUser.HTMLURL,
			Isadmin:   0,
			Name:      ghUser.Name,
			Avatar:    ghUser.AvatarURL,
		}
		user, err = models.CreateUser(data)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": fmt.Sprintf("Create user: %v, error: %v. ", user, err.Error())})
			return
		}
	}

	token, err := helper.CreteToken(user.ID, user.Name, user.Isadmin)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": fmt.Sprintf("Create JWT with error: %v. ", err.Error())})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "data": token})

	// if email is null, need to fetch again /user/emails
	// if ghUser.Email == "" {
	// 	if email, _ := fetchGithubPrimaryEmail(ctx, tok.AccessToken); email != "" {
	// 		ghUser.Email = email
	// 	}
	// }
}

// GetRankList
// @Param page query int false "page"
// @Param size query int false "size"
// @Success 200 {string} json "{"code":"200","data":""}"
// @Router /rank-list [get]
func GetRankList(c *gin.Context) {
	var params dto.UserRankDTO
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "invalid params"})
		return
	}

	user_list, count, err := models.GetUserRankList(params.Page, params.Size)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": fmt.Sprintf("Get User Rank List, error: %v. ", err.Error())})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": gin.H{
		"list":  user_list,
		"count": count,
	}})

}

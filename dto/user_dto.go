package dto

type SubmitListDTO struct {
	Page      int `form:"page,default=1"`
	Size      int `form:"size,default=10"`
	UserId    int `form:"user_id"`
	ProblemId int `form:"problem_id"`
	Status    int `form:"status"`
}

type GithubTokenDTO struct {
	Code  string `form:"code"  binding:"required"`
	State string `form:"state" binding:"required"`
}

type UserRankDTO struct {
	Page int `form:"page,default=1"`
	Size int `form:"size,default=10"`
}

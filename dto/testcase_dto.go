package dto

type GetTestcaseListDto struct {
	Page      int    `form:"page,default=1"`
	Size      int    `form:"size,default=10"`
	ProblemID uint64 `form:"problem_id" binding:"required"`
}

type CreateTestcaseDTO struct {
	ProblemID uint64 `json:"problem_id" binding:"required"`
	Input     string `json:"input" binding:"required"`
	Output    string `json:"output" binding:"required"`
}

type UpdateTestcaseDTO struct {
	Input  string `json:"input" binding:"required"`
	Output string `json:"output" binding:"required"`
}

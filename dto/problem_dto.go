package dto

type ProblemListDTO struct {
	Page       int    `form:"page,default=1"`
	Size       int    `form:"size,default=10"`
	CategoryId int    `form:"category_id"`
	Keyword    string `form:"keyword"`
}

type CreateProblemDTO struct {
	Title       string   `json:"title" binding:"required"`
	Content     string   `json:"content" binding:"required"`
	CategoryIds []uint64 `json:"category_ids"` // list of category id
	TestCases   []string `json:"test_case"`    // list of test case json string
	MaxRuntime  int      `json:"max_runtime"`
	MaxMem      int      `json:"max_mem"`
}

type CreateSubmitDTO struct {
	ProblemID uint64 `json:"problem_id" binding:"required"`
	Code      string `json:"code" binding:"required"`
}

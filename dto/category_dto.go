package dto

type GetCategoryDto struct {
	Page    int    `form:"page,default=1"`
	Size    int    `form:"size,default=10"`
	Keyword string `form:"keyword"`
}

type CreateCategoryDTO struct {
	Name     string `json:"name" binding:"required"`
	ParentID uint64 `json:"parent_id"`
}

type ModifyCategoryDTO struct {
	Name     string `json:"name"`
	ParentID uint64 `json:"parent_id"`
}

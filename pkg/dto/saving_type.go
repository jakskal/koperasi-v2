package dto

import "github.com/jakskal/koperasi-v2/internal/entity"

type CreateSavingTypeRequest struct {
	Name   string `json:"name" binding:"required"`
	Status *entity.TypeStatus `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type UpdateSavingTypeRequest struct {
	ID     int
	Name   string `json:"name"`
	Status *entity.TypeStatus `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type GetSavingTypeListRequest struct {
	Status *entity.TypeStatus `form:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

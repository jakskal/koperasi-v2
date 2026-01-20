package dto

import (
	"github.com/jakskal/koperasi-v2/internal/entity"
	"github.com/shopspring/decimal"
)

type CreateLoanTypeRequest struct {
	Name            string          `json:"name" binding:"required"`
	RatioPercentage decimal.Decimal `json:"ratio_percentage"`
	Status          *entity.TypeStatus `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type UpdateLoanTypeRequest struct {
	ID              int
	Name            string          `json:"name"`
	RatioPercentage decimal.Decimal `json:"ratio_percentage"`
	Status          *entity.TypeStatus `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type GetLoanTypeListRequest struct {
	Status *entity.TypeStatus `form:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type GetLoanTypeResponse struct {
	ID                 int             `json:"id"`
	Name               string          `json:"name"`
	RatioPercentage    float64         `json:"ratio_percentage"`
	Status             entity.TypeStatus `json:"status"`
	entity.TimeDefault `gorm:"embedded"`
}

func (l *GetLoanTypeResponse) FromEntity(req entity.LoanType) {
	l.ID = req.ID
	l.Name = req.Name
	l.RatioPercentage = req.RatioPercentage.InexactFloat64()
	l.Status = req.Status
	l.TimeDefault = req.TimeDefault
}

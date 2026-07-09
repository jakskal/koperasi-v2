package dto

import (
	"time"

	"github.com/jakskal/koperasi-v2/internal/entity"
	"github.com/shopspring/decimal"
)

type LoanSummary struct {
	TotalPrincipalPaid int64
	TotalInterestPaid  int64
}

type CreateLoanRequest struct {
	UserID               int             `json:"user_id" binding:"required"`
	Name                 string          `json:"name" binding:"required"`
	Amount               decimal.Decimal `json:"amount" binding:"required"`
	TransactionDate      time.Time       `json:"transaction_date" time_format:"2006-01-02" binding:"required"`
	LoanTypeID           int             `json:"loan_type_id" binding:"required"`
	RatioPercentage      decimal.Decimal
	TotalRatioAmount     decimal.Decimal
	InstallmentQtyTarget int    `json:"installment_qty_target" binding:"required"`
	Notes                string `json:"notes"`
}

func (s *CreateLoanRequest) WithInterest(in entity.LoanType) *CreateLoanRequest {
	percentage := decimal.NewFromFloat(0.01)
	s.RatioPercentage = in.RatioPercentage
	s.TotalRatioAmount = s.Amount.Mul(in.RatioPercentage.Mul(percentage))
	return s
}

func (s *CreateLoanRequest) ToLoanEntity() entity.Loan {
	return entity.Loan{
		UserID:               s.UserID,
		LoanTypeID:           s.LoanTypeID,
		Name:                 s.Name,
		Amount:               s.Amount,
		RatioPercentage:      s.RatioPercentage,
		TotalRatioAmount:     s.TotalRatioAmount,
		InstallmentQtyTarget: s.InstallmentQtyTarget,
		Notes:                s.Notes,
		TransactionDate:      s.TransactionDate,
	}
}

type UpdateLoanRequest struct {
	ID                   int
	Name                 string          `json:"name"`
	Amount               decimal.Decimal `json:"amount" binding:"required"`
	RatioPercentage      decimal.Decimal `json:"ratio_percentage"`
	TotalRatioAmount     decimal.Decimal `json:"total_ratio_amount"`
	InstallmentQtyTarget int             `json:"installment_qty_target"`
	Notes                string          `json:"notes"`
	ChangeNotes          string          `json:"change_notes"`
}

type GetLoanListRequest struct {
	TypeID       *int                `form:"type_id"`
	TypeStatus   *entity.TypeStatus  `form:"type_status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
	UserID       *int                `form:"user_id"`
	Keyword      string              `form:"keyword"`
	Page         int                 `form:"page"`
	PageSize     int                 `form:"page_size"`
	OrderBy      string              `form:"order_by"`
	Order        string              `form:"order"`
}

type GetQueryLoanListResponse struct {
	Loans      []entity.Loan        `json:"embedded"`
	Pagination BasePaginationResult `json:"pagination"`
}

type GetLoanListResponse struct {
	Loans      []entity.Loan        `json:"embedded"`
	Pagination BasePaginationResult `json:"pagination"`
}

type GetLoanResponse struct {
	ID                   int             `json:"id"`
	UserID               int             `json:"user_id"`
	LoanTypeID           int             `json:"loan_type_id"`
	Name                 string          `json:"name"`
	RatioPercentage      float64         `json:"ratio_percentage"`
	Amount               int64           `json:"amount"`
	TotalRatioAmount     int64           `json:"total_ratio_amount"`
	InstallmentQtyTarget int             `json:"installment_qty_target"`
	TransactionDate      time.Time       `json:"transaction_date"`
	Notes                string          `json:"notes"`
	TotalPrincipalPaid   int64           `json:"total_principal_paid"`
	TotalInterestPaid    int64           `json:"total_interest_paid"`
	RemainingPrincipal   int64           `json:"remaining_principal"`
	RemainingInterest    int64           `json:"remaining_interest"`
	entity.TimeDefault   `gorm:"embedded"`
	LoanChanges          []entity.LoanChange `gorm:"foreignKey:LoanID;references:ID" json:"loan_changes"`
	User                 entity.User     `json:"user"`
	LoanType             entity.LoanType `json:"loan_type"`
}

func (l *GetLoanResponse) FromEntity(in entity.Loan) {
	l.ID = in.ID
	l.UserID = in.UserID
	l.LoanTypeID = in.LoanTypeID
	l.Name = in.Name
	l.Amount = in.Amount.IntPart()
	l.RatioPercentage = in.RatioPercentage.InexactFloat64()
	l.TotalRatioAmount = in.TotalRatioAmount.IntPart()
	l.InstallmentQtyTarget = in.InstallmentQtyTarget
	l.TransactionDate = in.TransactionDate
	l.Notes = in.Notes
	l.TimeDefault = in.TimeDefault
	l.LoanChanges = in.LoanChanges
	l.User = in.User
	l.LoanType = in.LoanType
}

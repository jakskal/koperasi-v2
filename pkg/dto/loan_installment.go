package dto

import (
	"time"

	"github.com/jakskal/koperasi-v2/internal/entity"
	"github.com/shopspring/decimal"
)

type CreateLoanInstallmentRequest struct {
	LoanID            int                        `json:"loan_id" binding:"required"`
	TransactionTypeID entity.LoanTransactionType `json:"transaction_type_id" binding:"required,oneof=1 2"`
	PaymentDate       time.Time                  `json:"payment_date" binding:"required"`
	PrincipalAmount   decimal.Decimal            `json:"principal_amount"`
	InterestAmount    decimal.Decimal            `json:"interest_amount"`
	Notes             string                     `json:"notes"`
	Status            *entity.LoanInstallmentStatus `json:"status" binding:"omitempty,oneof=PENDING PAID OVERDUE CANCELLED"`
}

func (s *CreateLoanInstallmentRequest) ToLoanInstallmentEntity() entity.LoanInstallment {
	status := entity.INSTALLMENT_STATUS_PENDING
	if s.Status != nil {
		status = *s.Status
	}
	return entity.LoanInstallment{
		LoanID:            s.LoanID,
		TransactionTypeID: s.TransactionTypeID,
		Status:            status,
		PaymentDate:       s.PaymentDate,
		PrincipalAmount:   s.PrincipalAmount,
		InterestAmount:    s.InterestAmount,
		Notes:             s.Notes,
	}
}

type UpdateLoanInstallmentRequest struct {
	ID                int
	TransactionTypeID entity.LoanTransactionType `json:"transaction_type_id" binding:"required,oneof=1 2"`
	Status            *entity.LoanInstallmentStatus `json:"status" binding:"omitempty,oneof=PENDING PAID OVERDUE CANCELLED"`
	PaymentDate       time.Time                  `json:"payment_date" binding:"required"`
	PrincipalAmount   decimal.Decimal            `json:"principal_amount"`
	InterestAmount    decimal.Decimal            `json:"interest_amount"`
	Notes             string                     `json:"notes"`
	ChangeNotes       string                     `json:"change_notes"`
}

type UpdateLoanInstallmentStatusRequest struct {
	ID           int
	Status       entity.LoanInstallmentStatus `json:"status" binding:"required,oneof=PENDING PAID OVERDUE CANCELLED"`
	ChangeNotes  string                       `json:"change_notes"`
}

type GetLoanInstallmentListRequest struct {
	LoanID   *int   `form:"loan_id"`
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
	OrderBy  string `form:"order_by"`
	Order    string `form:"order"`
}

type GetQueryLoanInstallmentListResponse struct {
	LoanInstallments []entity.LoanInstallment `json:"embedded"`
	Pagination       BasePaginationResult     `json:"pagination"`
}

type GetLoanInstallmentListResponse struct {
	LoanInstallments []GetLoanInstallmentResponse `json:"embedded"`
	Pagination       BasePaginationResult         `json:"pagination"`
}

type GetLoanInstallmentResponse struct {
	ID                     int                        `json:"id"`
	LoanID                 int                        `json:"loan_id"`
	TransactionTypeID      entity.LoanTransactionType `json:"transaction_type_id"`
	TransactionTypeName    string                     `json:"transaction_type_name"`
	Status                 entity.LoanInstallmentStatus `json:"status"`
	PaymentDate            time.Time                  `json:"payment_date"`
	PrincipalAmount        float64                    `json:"principal_amount"`
	InterestAmount         float64                    `json:"interest_amount"`
	Notes                  string                     `json:"notes"`
	entity.TimeDefault     `gorm:"embedded"`
	LoanInstallmentChanges []entity.LoanInstallmentChange  `json:"installment_changes"`
	Loan                   *GetLoanInstallmentLoanResponse `json:"loan,omitempty"`
}

type GetLoanInstallmentLoanResponse struct {
	ID         int                                 `json:"id"`
	Name       string                              `json:"name"`
	UserID     int                                 `json:"user_id"`
	LoanTypeID int                                 `json:"loan_type_id"`
	Amount     float64                             `json:"amount"`
	User       *GetLoanInstallmentUserResponse     `json:"user,omitempty"`
	LoanType   *GetLoanInstallmentLoanTypeResponse `json:"loan_type,omitempty"`
}

type GetLoanInstallmentUserResponse struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type GetLoanInstallmentLoanTypeResponse struct {
	ID              int     `json:"id"`
	Name            string  `json:"name"`
	RatioPercentage float64 `json:"ratio_percentage"`
}

func (i *GetLoanInstallmentResponse) FromEntity(in entity.LoanInstallment) {
	i.ID = in.ID
	i.LoanID = in.LoanID
	i.TransactionTypeID = in.TransactionTypeID
	i.Status = in.Status
	i.PaymentDate = in.PaymentDate
	i.PrincipalAmount = in.PrincipalAmount.InexactFloat64()
	i.InterestAmount = in.InterestAmount.InexactFloat64()
	i.Notes = in.Notes
	i.TimeDefault = in.TimeDefault
	i.LoanInstallmentChanges = in.LoanInstallmentChanges

	// Set transaction type name
	switch in.TransactionTypeID {
	case 1:
		i.TransactionTypeName = "ADMIN"
	case 2:
		i.TransactionTypeName = "INSTALLMENT"
	}

	if in.Loan.ID != 0 {
		loanResp := &GetLoanInstallmentLoanResponse{
			ID:         in.Loan.ID,
			Name:       in.Loan.Name,
			UserID:     in.Loan.UserID,
			LoanTypeID: in.Loan.LoanTypeID,
			Amount:     in.Loan.Amount.InexactFloat64(),
		}

		if in.Loan.User.ID != 0 {
			loanResp.User = &GetLoanInstallmentUserResponse{
				ID:    in.Loan.User.ID,
				Name:  in.Loan.User.Name,
				Email: in.Loan.User.Email,
			}
		}

		if in.Loan.LoanType.ID != 0 {
			loanResp.LoanType = &GetLoanInstallmentLoanTypeResponse{
				ID:              in.Loan.LoanType.ID,
				Name:            in.Loan.LoanType.Name,
				RatioPercentage: in.Loan.LoanType.RatioPercentage.InexactFloat64(),
			}
		}

		i.Loan = loanResp
	}
}

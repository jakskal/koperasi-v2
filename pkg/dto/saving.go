package dto

import (
	"time"

	"github.com/jakskal/koperasi-v2/internal/entity"
)

type CreateSavingRequest struct {
	UserID            int                           `json:"user_id" binding:"required"`
	SavingTypeID      int                           `json:"saving_type_id" binding:"required"`
	TransactionTypeID *entity.SavingTransactionType `json:"transaction_type_id" binding:"required,oneof=1 2"`
	TransactionDate   time.Time                     `json:"transaction_date" time_format:"2006-01-02" binding:"required"`
	Amount            int                           `json:"amount"`
	Notes             string                        `json:"notes"`
}

func (s *CreateSavingRequest) ToSavingEntity() entity.Saving {
	return entity.Saving{
		UserID:            s.UserID,
		SavingTypeID:      s.SavingTypeID,
		TransactionTypeID: *s.TransactionTypeID,
		TransactionDate:   s.TransactionDate,
		Amount:            s.Amount,
		Notes:             s.Notes,
	}
}

type UpdateSavingRequest struct {
	ID                int
	Amount            int                          `json:"amount"`
	Notes             string                       `json:"notes"`
	ChangeNotes       string                       `json:"change_notes"`
	TransactionTypeID entity.SavingTransactionType `json:"transaction_type_id" binding:"oneof=1 2"`
	TransactionDate   time.Time                    `json:"transaction_date" time_format:"2006-01-02"`
}

type GetSavingListRequest struct {
	TypeID     *int               `form:"type_id"`
	TypeStatus *entity.TypeStatus `form:"type_status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
	UserID     *int               `form:"user_id"`
	Page       int                `form:"page"`
	PageSize   int                `form:"page_size"`
	OrderBy    string             `form:"order_by"`
	Order      string             `form:"order"`
	Keyword    string             `form:"keyword"`
}

type GetSavingListResponse struct {
	Savings    []GetSavingResponse  `json:"embedded"`
	Pagination BasePaginationResult `json:"pagination"`
}

type SavingSummaryByTypeResponse struct {
	SavingTypeID    int    `json:"saving_type_id"`
	SavingTypeName  string `json:"saving_type_name"`
	TotalDeposit    int64  `json:"total_deposit"`
	TotalWithdrawal int64  `json:"total_withdrawal"`
	Balance         int64  `json:"balance"`
}

type SavingSummaryResponse struct {
	UserID          int                           `json:"user_id"`
	TotalDeposit    int64                         `json:"total_deposit"`
	TotalWithdrawal int64                         `json:"total_withdrawal"`
	Balance         int64                         `json:"balance"`
	ByType          []SavingSummaryByTypeResponse `json:"by_type"`
}

type GetSavingResponse struct {
	ID                  int                          `json:"id"`
	UserID              int                          `json:"user_id"`
	SavingTypeID        int                          `json:"saving_type_id"`
	TransactionTypeID   entity.SavingTransactionType `json:"transaction_type_id"`
	TransactionTypeName string                       `json:"transaction_type_name"`
	TransactionDate     time.Time                    `json:"transaction_date"`
	Amount              int                          `json:"amount"`
	Notes               string                       `json:"notes"`
	entity.TimeDefault  `gorm:"embedded"`
	SavingChanges       []entity.SavingChange `json:"saving_changes,omitempty"`
	User                *entity.User          `json:"user,omitempty"`
	SavingType          *entity.SavingType    `json:"saving_type,omitempty"`
}

func (s *GetSavingResponse) FromEntity(in entity.Saving) {
	s.ID = in.ID
	s.UserID = in.UserID
	s.SavingTypeID = in.SavingTypeID
	s.TransactionTypeID = in.TransactionTypeID
	s.TransactionDate = in.TransactionDate
	s.Amount = in.Amount
	s.Notes = in.Notes
	s.TimeDefault = in.TimeDefault
	s.SavingChanges = in.SavingChanges
	s.User = &in.User
	s.SavingType = &in.SavingType

	// Set transaction type name
	switch in.TransactionTypeID {
	case 1:
		s.TransactionTypeName = "DEPOSIT"
	case 2:
		s.TransactionTypeName = "WITHDRAWAL"
	}
}

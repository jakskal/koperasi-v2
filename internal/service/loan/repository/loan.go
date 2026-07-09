package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jakskal/koperasi-v2/internal/entity"
	"github.com/jakskal/koperasi-v2/pkg/dto"
	"github.com/jakskal/koperasi-v2/pkg/middleware"
	"github.com/jakskal/koperasi-v2/pkg/paginator"
	"github.com/jakskal/koperasi-v2/pkg/token"
	"gorm.io/gorm"
)

type loanRepository struct {
	db *gorm.DB
}

func NewLoanRepository(DB *gorm.DB) LoanRepository {
	return &loanRepository{
		db: DB,
	}
}

func (r *loanRepository) Create(ctx context.Context, req entity.Loan) error {
	tx := r.db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Create(&req).Error; err != nil {
		tx.Rollback()
		return err
	}

	tx.Commit()
	return nil
}
func (r *loanRepository) Get(ctx context.Context, ID int) (entity.Loan, error) {
	var result entity.Loan
	if err := r.db.Preload("User").Preload("User.UserAttribute").Preload("LoanType").Where(&entity.Loan{ID: ID}).Where("deleted_at is NULL").First(&result).Error; err != nil {
		return result, err
	}
	return result, nil
}
func (r *loanRepository) GetUserLoanDetail(ctx context.Context, ID int, userID int) (entity.Loan, error) {
	var result entity.Loan
	if err := r.db.Preload("User").Preload("LoanType").Where(&entity.Loan{ID: ID, UserID: userID}).Where("deleted_at is NULL").First(&result).Error; err != nil {
		return result, err
	}
	return result, nil
}
func (r *loanRepository) List(ctx context.Context, req dto.GetLoanListRequest) (dto.GetQueryLoanListResponse, error) {
	var (
		result dto.GetQueryLoanListResponse
		loans  []entity.Loan
		count  int64
	)
	q := r.db.Model(&entity.Loan{}).Joins("User").Joins("LEFT JOIN user_attributes ON \"User\".attribute_id = user_attributes.id").Preload("User").Preload("User.UserAttribute").Preload("LoanType").Preload("LoanChanges").Where("loans.deleted_at is NULL")

	if req.TypeID != nil {
		q = q.Where("loan_type_id = ?", req.TypeID)
	}

	if req.TypeStatus != nil {
		q = q.Joins("LEFT JOIN loan_types ON loans.loan_type_id = loan_types.id").Where("loan_types.status = ?", *req.TypeStatus)
	}

	if req.UserID != nil {
		q = q.Where("user_id = ?", req.UserID)
	}

	if req.Keyword != "" {
		q = q.Where("\"User\".name ilike ? OR loans.name ilike ? OR user_attributes.member_id ilike ?",
			fmt.Sprint("%"+req.Keyword+"%"),
			fmt.Sprint("%"+req.Keyword+"%"),
			fmt.Sprint("%"+req.Keyword+"%"))
	}

	q.Count(&count)
	q = q.Scopes(paginator.PaginateGin(req.Page, req.PageSize)).Order("loans.updated_at DESC, loans.id DESC")
	resultQuery := q.Find(&loans)
	if err := resultQuery.Error; err != nil {
		return result, err
	}

	result.Loans = loans
	result.Pagination = dto.BasePaginationResult{
		Page:     req.Page,
		PageSize: req.PageSize,
		Count:    int(count),
	}

	return result, nil
}
func (r *loanRepository) Update(ctx context.Context, req dto.UpdateLoanRequest) error {
	var currentLoan entity.Loan

	tx := r.db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	err := r.db.Model(entity.Loan{}).Where("id = ? and deleted_at is null", req.ID).First(&currentLoan).Error
	if err != nil {
		return err
	}
	tokenInfo := ctx.Value(middleware.TokenInfoContextKey).(token.Claims)

	loanChanges := entity.LoanChange{
		LoanID:           currentLoan.ID,
		Name:             currentLoan.Name,
		Amount:           currentLoan.Amount,
		RatioPercentage:  currentLoan.RatioPercentage,
		TotalRatioAmount: currentLoan.TotalRatioAmount,
		Notes:            currentLoan.Notes,
		ChangesNotes:     req.ChangeNotes,
		CreatedBy:        tokenInfo.UserID,
	}

	if err := tx.Omit("LoanChanges").Updates(entity.Loan{
		ID:                   req.ID,
		Name:                 req.Name,
		Amount:               req.Amount,
		RatioPercentage:      req.RatioPercentage,
		TotalRatioAmount:     req.TotalRatioAmount,
		InstallmentQtyTarget: req.InstallmentQtyTarget,
		Notes:                req.Notes,
		TimeDefault:          entity.TimeDefault{UpdatedBy: &tokenInfo.UserID},
	}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Create(&loanChanges).Error; err != nil {
		tx.Rollback()
		return err
	}
	tx.Commit()

	return nil
}
func (r *loanRepository) Delete(ctx context.Context, ID int) error {
	tx := r.db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	tokenInfo := ctx.Value(middleware.TokenInfoContextKey).(token.Claims)

	timeNow := time.Now()
	if err := tx.Omit("SavingChanges").Updates(entity.Loan{
		ID: ID,
		TimeDefault: entity.TimeDefault{
			UpdatedBy: &tokenInfo.UserID,
			DeletedAt: &timeNow,
			DeletedBy: &tokenInfo.UserID},
	}).Error; err != nil {
		tx.Rollback()
		return err
	}

	tx.Commit()
	return nil
}

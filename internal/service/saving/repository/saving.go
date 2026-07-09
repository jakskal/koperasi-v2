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

type savingRepository struct {
	db *gorm.DB
}

func NewSavingRepository(db *gorm.DB) SavingRepository {
	return &savingRepository{
		db: db,
	}
}

func (r *savingRepository) Create(ctx context.Context, req entity.Saving) error {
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

func (r *savingRepository) Get(ctx context.Context, ID int) (entity.Saving, error) {
	var saving entity.Saving
	if err := r.db.Preload("User").Preload("User.UserAttribute").Preload("SavingType").Where(&entity.Saving{ID: ID}).Where("deleted_at is NULL").First(&saving).Error; err != nil {
		return saving, err
	}
	return saving, nil
}

func (r *savingRepository) GetUserSavingDetail(ctx context.Context, ID int, userID int) (entity.Saving, error) {
	var saving entity.Saving
	if err := r.db.Preload("User").Preload("User.UserAttribute").Preload("SavingType").Where(&entity.Saving{ID: ID, UserID: userID}).Where("deleted_at is NULL").First(&saving).Error; err != nil {
		return saving, err
	}
	return saving, nil
}

func (r *savingRepository) List(ctx context.Context, req dto.GetSavingListRequest) (dto.GetSavingListResponse, error) {
	var (
		result  dto.GetSavingListResponse
		savings []entity.Saving
		count   int64
	)
	q := r.db.Debug().Model(&entity.Saving{}).Joins("User").Preload("SavingChanges").Preload("User").Preload("User.UserAttribute").Preload("SavingType").Where("savings.deleted_at is NULL")

	if req.TypeID != nil {
		q = q.Where("saving_type_id = ?", req.TypeID)
	}

	if req.TypeStatus != nil {
		q = q.Joins("LEFT JOIN saving_types ON savings.saving_type_id = saving_types.id").Where("saving_types.status = ?", *req.TypeStatus)
	}

	if req.UserID != nil {
		q = q.Where("user_id = ?", req.UserID)
	}

	if req.Keyword != "" {
		q = q.Where("savings.id::text = ? OR name ilike ? ", req.Keyword, fmt.Sprint("%"+req.Keyword+"%"))
	}

	q.Count(&count)
	q = q.Scopes(paginator.PaginateGin(req.Page, req.PageSize)).Order("updated_at desc")
	resultQuery := q.Find(&savings)
	if err := resultQuery.Error; err != nil {
		return result, err
	}

	for _, v := range savings {
		tmp := dto.GetSavingResponse{}
		tmp.FromEntity(v)
		result.Savings = append(result.Savings, tmp)
	}
	result.Pagination = dto.BasePaginationResult{
		Page:     req.Page,
		PageSize: req.PageSize,
		Count:    int(count),
	}

	return result, nil
}

func (r *savingRepository) GetUserSavingSummary(ctx context.Context, userID int) (dto.SavingSummaryResponse, error) {
	var rows []dto.SavingSummaryByTypeResponse
	result := dto.SavingSummaryResponse{
		UserID: userID,
		ByType: []dto.SavingSummaryByTypeResponse{},
	}

	err := r.db.Table("savings").
		Select(`
			savings.saving_type_id,
			saving_types.name AS saving_type_name,
			COALESCE(SUM(CASE WHEN savings.transaction_type_id = ? THEN savings.amount ELSE 0 END), 0) AS total_deposit,
			COALESCE(SUM(CASE WHEN savings.transaction_type_id = ? THEN savings.amount ELSE 0 END), 0) AS total_withdrawal
		`, entity.SAVING_TRX_TYPE_DEPOSIT, entity.SAVING_TRX_TYPE_WITHDRAWAL).
		Joins("JOIN saving_types ON saving_types.id = savings.saving_type_id").
		Where("savings.user_id = ? AND savings.deleted_at IS NULL", userID).
		Group("savings.saving_type_id, saving_types.name").
		Order("saving_types.name ASC").
		Scan(&rows).Error
	if err != nil {
		return result, err
	}

	for i := range rows {
		rows[i].Balance = rows[i].TotalDeposit - rows[i].TotalWithdrawal
		result.TotalDeposit += rows[i].TotalDeposit
		result.TotalWithdrawal += rows[i].TotalWithdrawal
	}
	result.Balance = result.TotalDeposit - result.TotalWithdrawal
	result.ByType = rows

	return result, nil
}

func (r *savingRepository) GetUserSavingTypeBalance(ctx context.Context, userID int, savingTypeID int) (int64, error) {
	var balance int64

	err := r.db.Table("savings").
		Select(`
			COALESCE(SUM(CASE WHEN transaction_type_id = ? THEN amount ELSE 0 END), 0) -
			COALESCE(SUM(CASE WHEN transaction_type_id = ? THEN amount ELSE 0 END), 0)
		`, entity.SAVING_TRX_TYPE_DEPOSIT, entity.SAVING_TRX_TYPE_WITHDRAWAL).
		Where("user_id = ? AND saving_type_id = ? AND deleted_at IS NULL", userID, savingTypeID).
		Scan(&balance).Error
	if err != nil {
		return 0, err
	}

	return balance, nil
}

func (r *savingRepository) Update(ctx context.Context, req dto.UpdateSavingRequest) error {
	var currentSaving entity.Saving

	tx := r.db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	err := r.db.Model(entity.Saving{}).Where("id = ? and deleted_at is null", req.ID).First(&currentSaving).Error
	if err != nil {
		return err
	}
	tokenInfo := ctx.Value(middleware.TokenInfoContextKey).(token.Claims)

	savingChanges := entity.SavingChange{
		SavingID:          currentSaving.ID,
		TransactionTypeID: currentSaving.TransactionTypeID,
		TransactionDate:   currentSaving.TransactionDate,
		Notes:             currentSaving.Notes,
		Amount:            currentSaving.Amount,
		ChangesNotes:      req.ChangeNotes,
		CreatedAt:         currentSaving.CreatedAt,
		CreatedBy:         tokenInfo.UserID,
	}

	if err := tx.Omit("SavingChanges").Updates(entity.Saving{
		ID:                req.ID,
		Amount:            req.Amount,
		Notes:             req.Notes,
		TransactionTypeID: req.TransactionTypeID,
		TransactionDate:   req.TransactionDate,
		TimeDefault:       entity.TimeDefault{UpdatedBy: &tokenInfo.UserID},
	}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Create(&savingChanges).Error; err != nil {
		tx.Rollback()
		return err
	}
	tx.Commit()

	return nil
}

func (r *savingRepository) Delete(ctx context.Context, ID int) error {

	tx := r.db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	tokenInfo := ctx.Value(middleware.TokenInfoContextKey).(token.Claims)

	timeNow := time.Now()
	if err := tx.Omit("SavingChanges").Updates(entity.Saving{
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

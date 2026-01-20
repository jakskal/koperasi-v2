package repository

import (
	"context"

	"github.com/jakskal/koperasi-v2/internal/entity"
	"github.com/jakskal/koperasi-v2/pkg/dto"
	"github.com/jakskal/koperasi-v2/pkg/middleware"
	"github.com/jakskal/koperasi-v2/pkg/token"
)

func (r *savingRepository) CreateSavingTypes(ctx context.Context, req entity.SavingType) error {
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

	return tx.Commit().Error
}

func (r *savingRepository) UpdateSavingType(ctx context.Context, req dto.UpdateSavingTypeRequest) error {
	tx := r.db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	tokenInfo := ctx.Value(middleware.TokenInfoContextKey).(token.Claims)

	updateData := entity.SavingType{
		ID:   req.ID,
		Name: req.Name,
		TimeDefault: entity.TimeDefault{
			UpdatedBy: &tokenInfo.UserID,
		},
	}

	if req.Status != nil {
		updateData.Status = *req.Status
	}

	if err := tx.Updates(&updateData).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func (r *savingRepository) ListSavingType(ctx context.Context, req dto.GetSavingTypeListRequest) ([]entity.SavingType, error) {
	var result []entity.SavingType

	q := r.db.Model(entity.SavingType{}).Where("deleted_at is null")

	if req.Status != nil {
		q = q.Where("status = ?", *req.Status)
	}

	if err := q.Find(&result).Error; err != nil {
		return result, err
	}
	return result, nil
}

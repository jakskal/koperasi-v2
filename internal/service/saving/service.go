package saving

import (
	"context"
	"fmt"

	"github.com/jakskal/koperasi-v2/internal/entity"
	savingRepo "github.com/jakskal/koperasi-v2/internal/service/saving/repository"
	"github.com/jakskal/koperasi-v2/pkg/dto"
	"github.com/jakskal/koperasi-v2/pkg/middleware"
	"github.com/jakskal/koperasi-v2/pkg/token"
	"gorm.io/gorm"
)

type SavingService interface {
	Create(context.Context, dto.CreateSavingRequest) error
	List(context.Context, dto.GetSavingListRequest) (dto.GetSavingListResponse, error)
	Get(ctx context.Context, ID int) (entity.Saving, error)
	GetUserSavingSummary(ctx context.Context, userID int) (dto.SavingSummaryResponse, error)
	Update(context.Context, dto.UpdateSavingRequest) error
	Delete(ctx context.Context, ID int) error
	CreateSavingType(ctx context.Context, req dto.CreateSavingTypeRequest) error
	UpdateSavingType(context.Context, dto.UpdateSavingTypeRequest) error
	ListSavingType(context.Context, dto.GetSavingTypeListRequest) ([]entity.SavingType, error)
}

type savingService struct {
	savingRepo savingRepo.SavingRepository
}

func NewSavingService(db *gorm.DB) SavingService {
	return &savingService{
		savingRepo: savingRepo.NewSavingRepository(db),
	}
}

func (s *savingService) Create(ctx context.Context, req dto.CreateSavingRequest) error {
	if req.Amount <= 0 {
		return fmt.Errorf("saving amount must be greater than zero")
	}

	if *req.TransactionTypeID == entity.SAVING_TRX_TYPE_WITHDRAWAL {
		if err := s.ensureSufficientSavingBalance(ctx, req.UserID, req.SavingTypeID, req.Amount); err != nil {
			return err
		}
	}

	saving := req.ToSavingEntity()
	tokenInfo := ctx.Value(middleware.TokenInfoContextKey).(token.Claims)
	saving.CreatedBy = &tokenInfo.UserID
	err := s.savingRepo.Create(ctx, saving)
	if err != nil {
		return dto.ErrorWrap("failed create saving", err)
	}
	return nil
}

func (s *savingService) List(ctx context.Context, req dto.GetSavingListRequest) (dto.GetSavingListResponse, error) {
	res, err := s.savingRepo.List(ctx, req)
	if err != nil {
		return dto.GetSavingListResponse{}, dto.ErrorWrap("failed get saving list", err)
	}
	return res, nil
}

func (s *savingService) Get(ctx context.Context, id int) (entity.Saving, error) {
	res, err := s.savingRepo.Get(ctx, id)
	if err != nil {
		return entity.Saving{}, dto.ErrorWrap("failed get saving", err)
	}
	return res, nil
}

func (s *savingService) GetUserSavingSummary(ctx context.Context, userID int) (dto.SavingSummaryResponse, error) {
	res, err := s.savingRepo.GetUserSavingSummary(ctx, userID)
	if err != nil {
		return dto.SavingSummaryResponse{}, dto.ErrorWrap("failed get user saving summary", err)
	}
	return res, nil
}

func (s *savingService) Update(ctx context.Context, req dto.UpdateSavingRequest) error {
	if req.Amount <= 0 {
		return fmt.Errorf("saving amount must be greater than zero")
	}

	currentSaving, err := s.savingRepo.Get(ctx, req.ID)
	if err != nil {
		return dto.ErrorWrap("failed get current saving", err)
	}

	if err := s.ensureUpdatedSavingBalance(ctx, currentSaving, req); err != nil {
		return err
	}

	err = s.savingRepo.Update(ctx, req)
	if err != nil {
		return dto.ErrorWrap("failed update saving", err)
	}
	return nil
}

func (s *savingService) ensureSufficientSavingBalance(ctx context.Context, userID int, savingTypeID int, withdrawalAmount int) error {
	balance, err := s.savingRepo.GetUserSavingTypeBalance(ctx, userID, savingTypeID)
	if err != nil {
		return dto.ErrorWrap("failed get saving type balance", err)
	}

	if int64(withdrawalAmount) > balance {
		return fmt.Errorf("insufficient saving balance for this saving type")
	}

	return nil
}

func (s *savingService) ensureUpdatedSavingBalance(ctx context.Context, currentSaving entity.Saving, req dto.UpdateSavingRequest) error {
	balance, err := s.savingRepo.GetUserSavingTypeBalance(ctx, currentSaving.UserID, currentSaving.SavingTypeID)
	if err != nil {
		return dto.ErrorWrap("failed get saving type balance", err)
	}

	balanceWithoutCurrent := balance - savingTransactionEffect(currentSaving.TransactionTypeID, currentSaving.Amount)
	newBalance := balanceWithoutCurrent + savingTransactionEffect(req.TransactionTypeID, req.Amount)
	if newBalance < 0 {
		return fmt.Errorf("insufficient saving balance for this saving type")
	}

	return nil
}

func savingTransactionEffect(transactionType entity.SavingTransactionType, amount int) int64 {
	if transactionType == entity.SAVING_TRX_TYPE_WITHDRAWAL {
		return -int64(amount)
	}
	return int64(amount)
}

func (s *savingService) Delete(ctx context.Context, ID int) error {
	currentSaving, err := s.savingRepo.Get(ctx, ID)
	if err != nil {
		return dto.ErrorWrap("failed get current saving", err)
	}

	if err := s.ensureDeletedSavingBalance(ctx, currentSaving); err != nil {
		return err
	}

	err = s.savingRepo.Delete(ctx, ID)
	if err != nil {
		return dto.ErrorWrap("failed delete saving", err)
	}
	return nil
}

func (s *savingService) ensureDeletedSavingBalance(ctx context.Context, currentSaving entity.Saving) error {
	if currentSaving.TransactionTypeID == entity.SAVING_TRX_TYPE_WITHDRAWAL {
		return nil
	}

	balance, err := s.savingRepo.GetUserSavingTypeBalance(ctx, currentSaving.UserID, currentSaving.SavingTypeID)
	if err != nil {
		return dto.ErrorWrap("failed get saving type balance", err)
	}

	if balance-int64(currentSaving.Amount) < 0 {
		return fmt.Errorf("cannot delete this deposit because it would make saving balance negative")
	}

	return nil
}

func (s *savingService) CreateSavingType(ctx context.Context, req dto.CreateSavingTypeRequest) error {
	tokenInfo := ctx.Value(middleware.TokenInfoContextKey).(token.Claims)

	status := entity.TYPE_STATUS_ACTIVE
	if req.Status != nil {
		status = *req.Status
	}

	err := s.savingRepo.CreateSavingTypes(ctx, entity.SavingType{
		Name:   req.Name,
		Status: status,
		TimeDefault: entity.TimeDefault{
			CreatedBy: &tokenInfo.UserID,
		},
	})
	if err != nil {
		return dto.ErrorWrap("failed create saving type", err)
	}

	return nil
}

func (s *savingService) UpdateSavingType(ctx context.Context, req dto.UpdateSavingTypeRequest) error {

	err := s.savingRepo.UpdateSavingType(ctx, req)
	if err != nil {
		return dto.ErrorWrap("failed update saving type", err)
	}
	return nil
}

func (s *savingService) ListSavingType(ctx context.Context, req dto.GetSavingTypeListRequest) ([]entity.SavingType, error) {
	res, err := s.savingRepo.ListSavingType(ctx, req)
	if err != nil {
		return nil, dto.ErrorWrap("failed get saving type", err)
	}
	return res, nil
}

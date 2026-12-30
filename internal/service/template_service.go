package service

import (
	"errors"

	"finvera-be/internal/dto"
	"finvera-be/internal/models"
	"finvera-be/internal/repository"

	"github.com/google/uuid"
)

type TemplateService interface {
	CreateTemplate(userID uuid.UUID, req dto.CreateTemplateRequest) (*dto.TemplateResponse, error)
	GetTemplates(userID uuid.UUID, page, limit int) ([]dto.TemplateResponse, int64, error)
	GetTemplateByID(userID, templateID uuid.UUID) (*dto.TemplateResponse, error)
	UpdateTemplate(userID, templateID uuid.UUID, req dto.UpdateTemplateRequest) (*dto.TemplateResponse, error)
	DeleteTemplate(userID, templateID uuid.UUID) error
}

type templateService struct {
	repo         repository.TemplateRepository
	accountRepo  repository.AccountRepository
	categoryRepo repository.CategoryRepository
	tagRepo      repository.TagRepository
}

func NewTemplateService(
	repo repository.TemplateRepository,
	accountRepo repository.AccountRepository,
	categoryRepo repository.CategoryRepository,
	tagRepo repository.TagRepository,
) TemplateService {
	return &templateService{repo, accountRepo, categoryRepo, tagRepo}
}

// ── mapper ────────────────────────────────────────────────────────────────────

func mapTemplateToResponse(t *models.Template) *dto.TemplateResponse {
	if t == nil {
		return nil
	}
	var targetAcc *dto.AccountResponse
	if t.TargetAccount != nil {
		targetAcc = mapAccountToResponse(t.TargetAccount)
	}
	tags := make([]dto.TagResponse, 0, len(t.Tags))
	for i := range t.Tags {
		tags = append(tags, *mapTagToResponse(&t.Tags[i]))
	}
	return &dto.TemplateResponse{
		ID:            t.ID,
		TemplateName:  t.TemplateName,
		Type:          t.Type,
		Amount:        t.Amount,
		Account:       *mapAccountToResponse(&t.Account),
		TargetAccount: targetAcc,
		Category:      *mapCategoryToResponse(&t.Category),
		Note:          t.Note,
		Tags:          tags,
		CreatedAt:     t.CreatedAt,
		UpdatedAt:     t.UpdatedAt,
	}
}

// ── validation helper ─────────────────────────────────────────────────────────

func (s *templateService) validateFields(
	userID uuid.UUID,
	txType string,
	accountID uuid.UUID,
	targetAccountID *uuid.UUID,
	categoryID uuid.UUID,
	tagIDs []uuid.UUID,
) (account *models.Account, targetAccount *models.Account, tags []models.Tag, err error) {

	account, err = s.accountRepo.GetByID(accountID)
	if err != nil || account.UserID != userID {
		return nil, nil, nil, errors.New("invalid or unauthorized accountId")
	}

	cat, err := s.categoryRepo.GetByID(categoryID)
	if err != nil {
		return nil, nil, nil, errors.New("invalid categoryId")
	}
	if cat.UserID != nil && *cat.UserID != userID {
		return nil, nil, nil, errors.New("unauthorized categoryId")
	}

	if txType == "transfer" {
		if targetAccountID == nil {
			return nil, nil, nil, errors.New("targetAccountId is required for transfer templates")
		}
		if *targetAccountID == accountID {
			return nil, nil, nil, errors.New("targetAccountId must differ from accountId")
		}
		targetAccount, err = s.accountRepo.GetByID(*targetAccountID)
		if err != nil || targetAccount.UserID != userID {
			return nil, nil, nil, errors.New("invalid or unauthorized targetAccountId")
		}
	}

	if len(tagIDs) > 0 {
		found, err := s.tagRepo.GetByIDs(tagIDs)
		if err != nil {
			return nil, nil, nil, err
		}
		for i := range found {
			if found[i].UserID != userID {
				return nil, nil, nil, errors.New("unauthorized tagId")
			}
			tags = append(tags, found[i])
		}
	}
	return account, targetAccount, tags, nil
}

// ── CRUD ──────────────────────────────────────────────────────────────────────

func (s *templateService) CreateTemplate(userID uuid.UUID, req dto.CreateTemplateRequest) (*dto.TemplateResponse, error) {
	_, _, tags, err := s.validateFields(userID, req.Type, req.AccountID, req.TargetAccountID, req.CategoryID, req.TagIDs)
	if err != nil {
		return nil, err
	}

	t := &models.Template{
		UserID:          userID,
		TemplateName:    req.TemplateName,
		Type:            req.Type,
		Amount:          req.Amount,
		AccountID:       req.AccountID,
		TargetAccountID: req.TargetAccountID,
		CategoryID:      req.CategoryID,
		Note:            req.Note,
		Tags:            tags,
	}
	if err := s.repo.Create(t); err != nil {
		return nil, err
	}
	loaded, err := s.repo.GetByID(t.ID)
	if err != nil {
		return nil, err
	}
	return mapTemplateToResponse(loaded), nil
}

func (s *templateService) GetTemplates(userID uuid.UUID, page, limit int) ([]dto.TemplateResponse, int64, error) {
	templates, total, err := s.repo.GetByUserID(userID, page, limit)
	if err != nil {
		return nil, 0, err
	}
	out := make([]dto.TemplateResponse, 0, len(templates))
	for i := range templates {
		out = append(out, *mapTemplateToResponse(&templates[i]))
	}
	return out, total, nil
}

func (s *templateService) GetTemplateByID(userID, templateID uuid.UUID) (*dto.TemplateResponse, error) {
	t, err := s.repo.GetByID(templateID)
	if err != nil {
		return nil, err
	}
	if t.UserID != userID {
		return nil, errors.New("unauthorized: template does not belong to user")
	}
	return mapTemplateToResponse(t), nil
}

func (s *templateService) UpdateTemplate(userID, templateID uuid.UUID, req dto.UpdateTemplateRequest) (*dto.TemplateResponse, error) {
	t, err := s.repo.GetByID(templateID)
	if err != nil {
		return nil, err
	}
	if t.UserID != userID {
		return nil, errors.New("unauthorized: template does not belong to user")
	}

	_, _, tags, err := s.validateFields(userID, req.Type, req.AccountID, req.TargetAccountID, req.CategoryID, req.TagIDs)
	if err != nil {
		return nil, err
	}

	t.TemplateName = req.TemplateName
	t.Type = req.Type
	t.Amount = req.Amount
	t.AccountID = req.AccountID
	t.TargetAccountID = req.TargetAccountID
	t.CategoryID = req.CategoryID
	t.Note = req.Note
	t.Tags = tags

	if err := s.repo.Update(t); err != nil {
		return nil, err
	}
	loaded, err := s.repo.GetByID(templateID)
	if err != nil {
		return nil, err
	}
	return mapTemplateToResponse(loaded), nil
}

func (s *templateService) DeleteTemplate(userID, templateID uuid.UUID) error {
	t, err := s.repo.GetByID(templateID)
	if err != nil {
		return err
	}
	if t.UserID != userID {
		return errors.New("unauthorized: template does not belong to user")
	}
	return s.repo.Delete(templateID)
}

package service

import (
	"finvera-be/internal/dto"
	"finvera-be/internal/models"
	"finvera-be/internal/repository"
	"finvera-be/pkg/apperrors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TransactionService interface {
	CreateTransaction(userID uuid.UUID, req dto.TransactionRequest) (*dto.TransactionResponse, error)
	CreateTransactionWithTx(tx *gorm.DB, userID uuid.UUID, req dto.TransactionRequest) (*dto.TransactionResponse, error)
	GetTransactions(userID uuid.UUID, page, limit int, filter repository.TransactionFilter) ([]dto.TransactionResponse, int64, error)
	GetTransactionByID(userID, transactionID uuid.UUID) (*dto.TransactionResponse, error)
	UpdateTransaction(userID, transactionID uuid.UUID, req dto.TransactionRequest) (*dto.TransactionResponse, error)
	DeleteTransaction(userID, transactionID uuid.UUID) error
	GetSummary(userID uuid.UUID, months int) (*dto.TransactionSummaryResponse, error)
	GetRangeSummary(userID uuid.UUID, startDate, endDate string) (income, expense float64, err error)
	GetCategoryAggregation(userID uuid.UUID, startDate, endDate, txType string) (*dto.CategoryAggResponse, error)
}

type transactionService struct {
	repo         repository.TransactionRepository
	accountRepo  repository.AccountRepository
	categoryRepo repository.CategoryRepository
	tagRepo      repository.TagRepository
}

func NewTransactionService(
	repo repository.TransactionRepository,
	accountRepo repository.AccountRepository,
	categoryRepo repository.CategoryRepository,
	tagRepo repository.TagRepository,
) TransactionService {
	return &transactionService{
		repo:         repo,
		accountRepo:  accountRepo,
		categoryRepo: categoryRepo,
		tagRepo:      tagRepo,
	}
}

// ── Mapper helpers ────────────────────────────────────────────────────────────

func mapTransactionToResponse(t *models.Transaction) *dto.TransactionResponse {
	if t == nil {
		return nil
	}
	var targetAcc *dto.AccountResponse
	if t.TargetAccount != nil {
		targetAcc = mapAccountToResponse(t.TargetAccount)
	}
	var tags []dto.TagResponse
	for _, tag := range t.Tags {
		tags = append(tags, *mapTagToResponse(&tag))
	}
	return &dto.TransactionResponse{
		ID:            t.ID,
		Type:          t.Type,
		Amount:        t.Amount,
		Currency:      t.Currency,
		Account:       *mapAccountToResponse(&t.Account),
		TargetAccount: targetAcc,
		Category:      *mapCategoryToResponse(&t.Category),
		Date:          t.Date,
		Note:          t.Note,
		Tags:          tags,
		CreatedAt:     t.CreatedAt,
	}
}

// ── Validation helpers ────────────────────────────────────────────────────────

func (s *transactionService) validateTransactionRequest(
	userID uuid.UUID,
	req dto.TransactionRequest,
) (account *models.Account, targetAccount *models.Account, tags []models.Tag, err error) {
	// Validate account ownership
	account, err = s.accountRepo.GetByID(req.AccountID)
	if err != nil || account.UserID != userID {
		return nil, nil, nil, apperrors.NewForbidden("invalid or unauthorized accountId")
	}

	// Validate category
	category, err := s.categoryRepo.GetByID(req.CategoryID)
	if err != nil {
		return nil, nil, nil, apperrors.NewBadRequest("invalid categoryId")
	}
	if category.UserID != nil && *category.UserID != userID {
		return nil, nil, nil, apperrors.NewForbidden("unauthorized categoryId")
	}

	// Transfer-specific validation
	if req.Type == "transfer" {
		if req.TargetAccountID == nil {
			return nil, nil, nil, apperrors.NewBadRequest("targetAccountId is required for transfer transactions")
		}
		if *req.TargetAccountID == req.AccountID {
			return nil, nil, nil, apperrors.NewBadRequest("target account must be different from source account")
		}
		targetAccount, err = s.accountRepo.GetByID(*req.TargetAccountID)
		if err != nil || targetAccount.UserID != userID {
			return nil, nil, nil, apperrors.NewForbidden("invalid or unauthorized targetAccountId")
		}
	} else if req.TargetAccountID != nil {
		return nil, nil, nil, apperrors.NewBadRequest("targetAccountId should only be provided for transfer transactions")
	}

	// Validate tags ownership
	if len(req.TagIDs) > 0 {
		foundTags, err := s.tagRepo.GetByIDs(req.TagIDs)
		if err != nil {
			return nil, nil, nil, err
		}
		if len(foundTags) != len(req.TagIDs) {
			return nil, nil, nil, apperrors.NewBadRequest("invalid tagId found")
		}
		for _, tag := range foundTags {
			if tag.UserID != userID {
				return nil, nil, nil, apperrors.NewForbidden("invalid or unauthorized tagId")
			}
			tags = append(tags, tag)
		}
	}

	return account, targetAccount, tags, nil
}

// ── Balance helpers ───────────────────────────────────────────────────────────

func applyBalance(tx *gorm.DB, txType string, amount float64, accountID uuid.UUID, targetAccountID *uuid.UUID) error {
	switch txType {
	case "income":
		return tx.Model(&models.Account{}).
			Where("id = ?", accountID).
			Update("balance", gorm.Expr("balance + ?", amount)).Error
	case "expense":
		return tx.Model(&models.Account{}).
			Where("id = ?", accountID).
			Update("balance", gorm.Expr("balance - ?", amount)).Error
	case "transfer":
		if targetAccountID == nil {
			return apperrors.NewBadRequest("targetAccountId is required for transfer transactions")
		}
		if err := tx.Model(&models.Account{}).
			Where("id = ?", accountID).
			Update("balance", gorm.Expr("balance - ?", amount)).Error; err != nil {
			return err
		}
		return tx.Model(&models.Account{}).
			Where("id = ?", *targetAccountID).
			Update("balance", gorm.Expr("balance + ?", amount)).Error
	}
	return nil
}

func (s *transactionService) revertBalance(tx *gorm.DB, transaction *models.Transaction) error {
	switch transaction.Type {
	case "income":
		return tx.Model(&models.Account{}).
			Where("id = ?", transaction.AccountID).
			Update("balance", gorm.Expr("balance - ?", transaction.Amount)).Error
	case "expense":
		return tx.Model(&models.Account{}).
			Where("id = ?", transaction.AccountID).
			Update("balance", gorm.Expr("balance + ?", transaction.Amount)).Error
	case "transfer":
		if err := tx.Model(&models.Account{}).
			Where("id = ?", transaction.AccountID).
			Update("balance", gorm.Expr("balance + ?", transaction.Amount)).Error; err != nil {
			return err
		}
		if transaction.TargetAccountID != nil {
			return tx.Model(&models.Account{}).
				Where("id = ?", *transaction.TargetAccountID).
				Update("balance", gorm.Expr("balance - ?", transaction.Amount)).Error
		}
	}
	return nil
}

// ── Service methods ───────────────────────────────────────────────────────────

func (s *transactionService) CreateTransaction(userID uuid.UUID, req dto.TransactionRequest) (*dto.TransactionResponse, error) {
	db := s.repo.GetDB()
	var resp *dto.TransactionResponse
	err := db.Transaction(func(tx *gorm.DB) error {
		var errTx error
		resp, errTx = s.CreateTransactionWithTx(tx, userID, req)
		return errTx
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *transactionService) CreateTransactionWithTx(tx *gorm.DB, userID uuid.UUID, req dto.TransactionRequest) (*dto.TransactionResponse, error) {
	account, _, tags, err := s.validateTransactionRequest(userID, req)
	if err != nil {
		return nil, err
	}

	transaction := &models.Transaction{
		ID:              uuid.New(),
		UserID:          userID,
		Type:            req.Type,
		Amount:          req.Amount,
		Currency:        account.Currency,
		AccountID:       req.AccountID,
		TargetAccountID: req.TargetAccountID,
		CategoryID:      req.CategoryID,
		Date:            req.Date,
		Note:            req.Note,
		Tags:            tags,
	}

	if err := s.repo.CreateWithTx(tx, transaction); err != nil {
		return nil, err
	}
	if err := applyBalance(tx, req.Type, req.Amount, req.AccountID, req.TargetAccountID); err != nil {
		return nil, err
	}

	// Reload transaction within tx to get updated account balance
	var reloaded models.Transaction
	if err := tx.Preload("Account").Preload("TargetAccount").Preload("Category").Preload("Tags").First(&reloaded, "id = ?", transaction.ID).Error; err != nil {
		return nil, err
	}
	return mapTransactionToResponse(&reloaded), nil
}

func (s *transactionService) GetTransactions(userID uuid.UUID, page, limit int, filter repository.TransactionFilter) ([]dto.TransactionResponse, int64, error) {
	transactions, total, err := s.repo.GetByUserID(userID, page, limit, filter)
	if err != nil {
		return nil, 0, err
	}
	responses := make([]dto.TransactionResponse, 0, len(transactions))
	for i := range transactions {
		responses = append(responses, *mapTransactionToResponse(&transactions[i]))
	}
	return responses, total, nil
}

func (s *transactionService) GetTransactionByID(userID, transactionID uuid.UUID) (*dto.TransactionResponse, error) {
	transaction, err := s.repo.GetByID(transactionID)
	if err != nil {
		return nil, err
	}
	if transaction.UserID != userID {
		return nil, apperrors.NewNotFound("transaction not found")
	}
	return mapTransactionToResponse(transaction), nil
}

func (s *transactionService) UpdateTransaction(userID, transactionID uuid.UUID, req dto.TransactionRequest) (*dto.TransactionResponse, error) {
	account, _, tags, err := s.validateTransactionRequest(userID, req)
	if err != nil {
		return nil, err
	}

	db := s.repo.GetDB()
	if err := db.Transaction(func(tx *gorm.DB) error {
		// Read and lock the row inside the transaction to prevent concurrent double-revert/apply
		var transaction models.Transaction
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&transaction, "id = ?", transactionID).Error; err != nil {
			return err
		}
		if transaction.UserID != userID {
			return apperrors.NewNotFound("transaction not found")
		}

		// 1. Revert old balances atomically
		if err := s.revertBalance(tx, &transaction); err != nil {
			return err
		}
		// 2. Clear old many2many tags
		if err := tx.Model(&transaction).Association("Tags").Clear(); err != nil {
			return err
		}
		// 3. Update fields
		transaction.Type = req.Type
		transaction.Amount = req.Amount
		transaction.Currency = account.Currency
		transaction.AccountID = req.AccountID
		transaction.TargetAccountID = req.TargetAccountID
		transaction.CategoryID = req.CategoryID
		transaction.Date = req.Date
		transaction.Note = req.Note
		transaction.Tags = tags
		if err := tx.Save(&transaction).Error; err != nil {
			return err
		}
		// 4. Apply new balances atomically
		return applyBalance(tx, req.Type, req.Amount, req.AccountID, req.TargetAccountID)
	}); err != nil {
		return nil, err
	}

	reloaded, err := s.repo.GetByID(transactionID)
	if err != nil {
		return nil, err
	}
	return mapTransactionToResponse(reloaded), nil
}

func (s *transactionService) DeleteTransaction(userID, transactionID uuid.UUID) error {
	db := s.repo.GetDB()
	return db.Transaction(func(tx *gorm.DB) error {
		// Read and lock the row inside the transaction to prevent concurrent double-revert
		var transaction models.Transaction
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&transaction, "id = ?", transactionID).Error; err != nil {
			return err
		}
		if transaction.UserID != userID {
			return apperrors.NewNotFound("transaction not found")
		}

		if err := s.revertBalance(tx, &transaction); err != nil {
			return err
		}
		if err := tx.Model(&transaction).Association("Tags").Clear(); err != nil {
			return err
		}
		return s.repo.DeleteWithTx(tx, transactionID)
	})
}

// GetSummary computes income/expense totals and monthly breakdown entirely in the
// database — no rows are loaded into application memory.
func (s *transactionService) GetSummary(userID uuid.UUID, months int) (*dto.TransactionSummaryResponse, error) {
	if months <= 0 {
		months = 12
	}

	db := s.repo.GetDB()
	cutoff := time.Now().UTC().AddDate(0, -months, 0)

	type row struct {
		Year    int
		Month   int
		Income  float64
		Expense float64
	}

	var rows []row
	err := db.Raw(`
		SELECT
			EXTRACT(YEAR  FROM date)::int AS year,
			EXTRACT(MONTH FROM date)::int AS month,
			COALESCE(SUM(CASE WHEN type = 'income'  THEN amount ELSE 0 END), 0) AS income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) AS expense
		FROM transactions
		WHERE user_id = ?
		  AND type    != 'transfer'
		  AND date    >= ?
		  AND deleted_at IS NULL
		GROUP BY EXTRACT(YEAR FROM date), EXTRACT(MONTH FROM date)
		ORDER BY year ASC, month ASC
	`, userID, cutoff).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	monthNames := [...]string{"", "Jan", "Feb", "Mar", "Apr", "May", "Jun",
		"Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

	var totalIncome, totalExpense float64
	monthly := make([]dto.MonthlyTotals, 0, len(rows))
	for _, r := range rows {
		totalIncome += r.Income
		totalExpense += r.Expense
		label := ""
		if r.Month >= 1 && r.Month <= 12 {
			label = monthNames[r.Month]
		}
		monthly = append(monthly, dto.MonthlyTotals{
			Year:    r.Year,
			Month:   r.Month,
			Label:   label,
			Income:  r.Income,
			Expense: r.Expense,
		})
	}

	return &dto.TransactionSummaryResponse{
		TotalIncome:  totalIncome,
		TotalExpense: totalExpense,
		NetFlow:      totalIncome - totalExpense,
		Monthly:      monthly,
	}, nil
}

// GetRangeSummary computes income/expense totals for an arbitrary date range entirely in
// the database. Used by the frontend to replace in-memory getTotalsForRange() calls that
// only had access to the last 3 months of transactions.
func (s *transactionService) GetRangeSummary(userID uuid.UUID, startDate, endDate string) (income, expense float64, err error) {
	db := s.repo.GetDB()

	type result struct {
		Income  float64
		Expense float64
	}
	var r result

	query := db.Raw(`
		SELECT
			COALESCE(SUM(CASE WHEN type = 'income'  THEN amount ELSE 0 END), 0) AS income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) AS expense
		FROM transactions
		WHERE user_id    = ?
		  AND type      != 'transfer'
		  AND deleted_at IS NULL
		  AND date      >= ?
		  AND date      <= ?
	`, userID, startDate, endDate)

	if err := query.Scan(&r).Error; err != nil {
		return 0, 0, err
	}
	return r.Income, r.Expense, nil
}

// GetCategoryAggregation returns total income/expense grouped by category for
// a date range. Used by Statistics and Insights pages so they don't have to
// load all transactions into the browser.
func (s *transactionService) GetCategoryAggregation(userID uuid.UUID, startDate, endDate, txType string) (*dto.CategoryAggResponse, error) {
	db := s.repo.GetDB()

	type row struct {
		CategoryID   string
		CategoryName string
		CategoryIcon string
		Type         string
		Total        float64
	}

	var rows []row
	var err error
	if txType != "" {
		err = db.Raw(`
			SELECT
				c.id    AS category_id,
				c.name  AS category_name,
				c.icon  AS category_icon,
				t.type  AS type,
				COALESCE(SUM(t.amount), 0) AS total
			FROM transactions t
			JOIN categories c ON c.id = t.category_id
			WHERE t.user_id    = ?
			  AND t.deleted_at IS NULL
			  AND t.date      >= ?
			  AND t.date      <= ?
			  AND t.type       = ?
			GROUP BY c.id, c.name, c.icon, t.type
			ORDER BY total DESC
		`, userID, startDate, endDate, txType).Scan(&rows).Error
	} else {
		err = db.Raw(`
			SELECT
				c.id    AS category_id,
				c.name  AS category_name,
				c.icon  AS category_icon,
				t.type  AS type,
				COALESCE(SUM(t.amount), 0) AS total
			FROM transactions t
			JOIN categories c ON c.id = t.category_id
			WHERE t.user_id    = ?
			  AND t.deleted_at IS NULL
			  AND t.date      >= ?
			  AND t.date      <= ?
			  AND t.type      != 'transfer'
			GROUP BY c.id, c.name, c.icon, t.type
			ORDER BY total DESC
		`, userID, startDate, endDate).Scan(&rows).Error
	}
	if err != nil {
		return nil, err
	}

	items := make([]dto.CategoryAggItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, dto.CategoryAggItem{
			CategoryID:   r.CategoryID,
			CategoryName: r.CategoryName,
			CategoryIcon: r.CategoryIcon,
			Type:         r.Type,
			Total:        r.Total,
		})
	}

	return &dto.CategoryAggResponse{
		StartDate: startDate,
		EndDate:   endDate,
		Items:     items,
	}, nil
}

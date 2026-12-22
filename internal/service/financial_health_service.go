package service

import (
	"math"
	"time"

	"finvera-be/internal/dto"
	"finvera-be/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FinancialHealthService interface {
	GetHealth(userID uuid.UUID, year int) (*dto.FinancialHealthResponse, error)
}

type financialHealthService struct {
	db *gorm.DB
}

func NewFinancialHealthService(db *gorm.DB) FinancialHealthService {
	return &financialHealthService{db: db}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func ratioStatus(value, goodMax, warnMax float64, inverse bool) string {
	// inverse=true  → higher is better (e.g. savings ratio, solvability)
	// inverse=false → lower is better (e.g. debt ratio)
	if inverse {
		if value >= goodMax {
			return "good"
		} else if value >= warnMax {
			return "warning"
		}
		return "poor"
	}
	if value <= goodMax {
		return "good"
	} else if value <= warnMax {
		return "warning"
	}
	return "poor"
}

// ── monthly aggregates ────────────────────────────────────────────────────────

type monthlyAgg struct {
	Month   int
	Year    int
	Income  float64
	Expense float64
}

func (s *financialHealthService) last3MonthsAvg(userID uuid.UUID) (avgIncome, avgExpense float64) {
	now := time.Now()
	var rows []monthlyAgg

	s.db.Raw(`
		SELECT
			EXTRACT(MONTH FROM date)::int AS month,
			EXTRACT(YEAR  FROM date)::int AS year,
			COALESCE(SUM(CASE WHEN type='income'  THEN amount ELSE 0 END), 0) AS income,
			COALESCE(SUM(CASE WHEN type='expense' THEN amount ELSE 0 END), 0) AS expense
		FROM transactions
		WHERE user_id = ?
		  AND deleted_at IS NULL
		  AND date >= ?
		GROUP BY EXTRACT(YEAR FROM date), EXTRACT(MONTH FROM date)
	`, userID, now.AddDate(0, -3, 0)).Scan(&rows)

	if len(rows) == 0 {
		return 0, 0
	}
	var totalInc, totalExp float64
	for _, r := range rows {
		totalInc += r.Income
		totalExp += r.Expense
	}
	n := float64(len(rows))
	return totalInc / n, totalExp / n
}

// ── GetHealth ─────────────────────────────────────────────────────────────────

func (s *financialHealthService) GetHealth(userID uuid.UUID, year int) (*dto.FinancialHealthResponse, error) {
	// 1. Accounts — assets vs liabilities
	var accounts []models.Account
	s.db.Where("user_id = ? AND deleted_at IS NULL", userID).Find(&accounts)

	var totalAssets, totalLiabilities float64
	for _, a := range accounts {
		if a.Type == "asset" {
			totalAssets += a.Balance
		} else if a.Type == "liability" {
			totalLiabilities += math.Abs(a.Balance)
		}
	}
	netWorth := totalAssets - totalLiabilities

	// 2. Monthly income / expense averages (last 3 months)
	avgIncome, avgExpense := s.last3MonthsAvg(userID)

	// 3. Active scheduled expenses → cicilan proxy
	var scheduleds []models.ScheduledTransaction
	s.db.Where("user_id = ? AND type = 'expense' AND is_active = true AND deleted_at IS NULL", userID).
		Find(&scheduleds)
	var monthlyCicilan float64
	for _, sc := range scheduleds {
		switch sc.Frequency {
		case "daily":
			monthlyCicilan += sc.Amount * 30
		case "weekly":
			monthlyCicilan += sc.Amount * 4.33
		case "monthly":
			monthlyCicilan += sc.Amount
		case "yearly":
			monthlyCicilan += sc.Amount / 12
		}
	}

	// 4. Liquid assets = balance of asset accounts (simple proxy)
	liquidAssets := totalAssets // simplified; all asset balances treated as liquid

	// ── Compute ratios ────────────────────────────────────────────────────────

	// Rasio Likuiditas = kas / pengeluaran bulanan rata-rata
	var liquidityValue float64
	if avgExpense > 0 {
		liquidityValue = round2(liquidAssets / avgExpense)
	}

	// Rasio Tabungan = (income - expense) / income
	var savingsValue float64
	if avgIncome > 0 {
		savingsValue = round2(((avgIncome - avgExpense) / avgIncome) * 100)
	}

	// Rasio Utang terhadap Aset
	var debtToAssetValue float64
	if totalAssets > 0 {
		debtToAssetValue = round2((totalLiabilities / totalAssets) * 100)
	}

	// Rasio Cicilan (Debt Repayment)
	var debtRepaymentValue float64
	if avgIncome > 0 {
		debtRepaymentValue = round2((monthlyCicilan / avgIncome) * 100)
	}

	// Rasio Solvabilitas = net worth / total assets
	var solvabilityValue float64
	if totalAssets > 0 {
		solvabilityValue = round2((netWorth / totalAssets) * 100)
	}

	resp := &dto.FinancialHealthResponse{
		Year:             year,
		NetWorth:         round2(netWorth),
		TotalAssets:      round2(totalAssets),
		TotalLiabilities: round2(totalLiabilities),
		MonthlyIncome:    round2(avgIncome),
		MonthlyExpense:   round2(avgExpense),
		MonthlyCicilan:   round2(monthlyCicilan),
	}

	resp.Ratios.Liquidity = dto.RatioItem{
		Value:  liquidityValue,
		Ideal:  "≥ 3×",
		Status: ratioStatus(liquidityValue, 6, 3, true),
		Label:  "Rasio Likuiditas",
		Note:   "Total aset ÷ pengeluaran bulanan rata-rata. Idealnya cukup untuk 3–6 bulan.",
	}
	resp.Ratios.Savings = dto.RatioItem{
		Value:  savingsValue,
		Ideal:  "≥ 20%",
		Status: ratioStatus(savingsValue, 100, 20, true), // good ≥ 20%, warn ≥ 10%
		Label:  "Rasio Tabungan",
		Note:   "(Pendapatan − Pengeluaran) ÷ Pendapatan bulan ini.",
	}
	// fix savings: good ≥ 20, warning ≥ 10, poor < 10
	if savingsValue >= 20 {
		resp.Ratios.Savings.Status = "good"
	} else if savingsValue >= 10 {
		resp.Ratios.Savings.Status = "warning"
	} else {
		resp.Ratios.Savings.Status = "poor"
	}

	resp.Ratios.DebtToAsset = dto.RatioItem{
		Value:  debtToAssetValue,
		Ideal:  "< 50%",
		Status: ratioStatus(debtToAssetValue, 50, 70, false),
		Label:  "Rasio Utang terhadap Aset",
		Note:   "Total kewajiban ÷ total aset. Semakin rendah semakin sehat.",
	}
	resp.Ratios.DebtRepayment = dto.RatioItem{
		Value:  debtRepaymentValue,
		Ideal:  "< 35%",
		Status: ratioStatus(debtRepaymentValue, 35, 50, false),
		Label:  "Rasio Kemampuan Cicilan",
		Note:   "Total cicilan aktif ÷ pendapatan bulanan rata-rata.",
	}
	resp.Ratios.Solvability = dto.RatioItem{
		Value:  solvabilityValue,
		Ideal:  "> 0%",
		Status: ratioStatus(solvabilityValue, 100, 0, true),
		Label:  "Rasio Solvabilitas",
		Note:   "Nilai kekayaan bersih ÷ total aset. Positif artinya aset lebih besar dari utang.",
	}
	if solvabilityValue > 0 {
		resp.Ratios.Solvability.Status = "good"
	} else {
		resp.Ratios.Solvability.Status = "poor"
	}

	return resp, nil
}

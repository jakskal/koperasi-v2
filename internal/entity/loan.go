package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

type LoanTransactionType int
type LoanInstallmentStatus string
type TypeStatus string

const (
	LOAN_TRX_TYPE_ADMIN LoanTransactionType = iota + 1
	LOAN_TRX_TYPE_INSTALLMENT
)

const (
	INSTALLMENT_STATUS_PENDING   LoanInstallmentStatus = "PENDING"
	INSTALLMENT_STATUS_PAID      LoanInstallmentStatus = "PAID"
	INSTALLMENT_STATUS_OVERDUE   LoanInstallmentStatus = "OVERDUE"
	INSTALLMENT_STATUS_CANCELLED LoanInstallmentStatus = "CANCELLED"
)

const (
	TYPE_STATUS_ACTIVE   TypeStatus = "ACTIVE"
	TYPE_STATUS_INACTIVE TypeStatus = "INACTIVE"
)

type LoanType struct {
	ID              int             `json:"id"`
	Name            string          `json:"name"`
	RatioPercentage decimal.Decimal `json:"ratio_percentage"`
	Status          TypeStatus      `json:"status"`
	TimeDefault     `gorm:"embedded"`
}

type Loan struct {
	ID                   int             `json:"id"`
	UserID               int             `json:"user_id"`
	LoanTypeID           int             `json:"loan_type_id"`
	Name                 string          `json:"name"`
	Amount               decimal.Decimal `json:"amount"`
	RatioPercentage      decimal.Decimal `json:"ratio_percentage"`
	TotalRatioAmount     decimal.Decimal `json:"total_ratio_amount"`
	InstallmentQtyTarget int             `json:"installment_qty_target"`
	TransactionDate      time.Time       `json:"transaction_date"`
	Notes                string          `json:"notes"`
	TimeDefault          `gorm:"embedded"`
	LoanChanges          []LoanChange `gorm:"foreignKey:LoanID;references:ID" json:"loan_changes"`
	User                 User         `gorm:"foreignKey:UserID;references:ID" json:"user"`
	LoanType             LoanType     `gorm:"foreignKey:LoanTypeID;references:ID" json:"loan_type"`
}

type LoanChange struct {
	ID               int             `json:"id"`
	LoanID           int             `json:"loan_id"`
	Name             string          `json:"name"`
	Amount           decimal.Decimal `json:"amount"`
	RatioPercentage  decimal.Decimal `json:"ratio_percentage"`
	TotalRatioAmount decimal.Decimal `json:"total_ratio_amount"`
	Notes            string          `json:"notes"`
	ChangesNotes     string          `json:"change_notes"`
	CreatedAt        time.Time       `json:"created_at"`
	CreatedBy        int             `json:"created_by"`
}

type LoanInstallment struct {
	ID                     int
	LoanID                 int
	TransactionTypeID      LoanTransactionType
	Status                 LoanInstallmentStatus
	PaymentDate            time.Time
	PrincipalAmount        decimal.Decimal
	InterestAmount         decimal.Decimal
	Notes                  string
	TimeDefault            `gorm:"embedded"`
	LoanInstallmentChanges []LoanInstallmentChange `gorm:"foreignKey:LoanInstallmentID;references:ID" json:"installment_changes"`
	Loan                   Loan                    `gorm:"foreignKey:LoanID;references:ID" json:"loan"`
}

type LoanInstallmentChange struct {
	ID                int
	LoanInstallmentID int
	TransactionTypeID LoanTransactionType
	Status            LoanInstallmentStatus
	PaymentDate       time.Time
	PrincipalAmount   decimal.Decimal
	InterestAmount    decimal.Decimal
	Notes             string
	ChangesNotes      string
	CreatedAt         time.Time `json:"created_at"`
	CreatedBy         int       `json:"created_by"`
}

package entities

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// type PixOutput struct {
// 	ID            string
// 	FromAccount   string
// 	ToAccount     string
// 	Amount        float64
// 	ScheduledDate time.Time
// 	Status        string // "PENDING", "PROCESSING", "COMPLETED", "FAILED"
// }

type RecurrenceType string
type PixStatusType string
type PixKind string

const (
	Instant     RecurrenceType = "INSTANT"
	Single      RecurrenceType = "SINGLE"
	Weekly      RecurrenceType = "WEEKLY"
	Monthly     RecurrenceType = "MONTHLY"
	Anually     RecurrenceType = "ANNUALLY"
	CustomDates RecurrenceType = "CUSTOM"
)

const (
	Created    PixStatusType = "CREATED"
	Pending    PixStatusType = "PENDING"
	Processing PixStatusType = "PROCESSING"
	Completed  PixStatusType = "COMPLETED"
	Failed     PixStatusType = "FAILED"
)

const (
	TaxId         PixKind = "PIX_TAX_ID"
	Cnpj          PixKind = "PIX_CNPJ_ID"
	Manual        PixKind = "PIX_MANUAL"
	Email         PixKind = "PIX_EMAIL"
	Random        PixKind = "PIX_RANDOM_KEY"
	QrCodeStatic  PixKind = "COMPLETED"
	QrCodeDynamic PixKind = "FAILED"
)

type AccountInfo struct {
	Type   string `bson:"type" json:"type"`   // ex: "PIX_KEY", "BANK_ACCOUNT"
	Value  string `bson:"value" json:"value"` // ex: "joao@email.com" ou "12345-6"
	Agency string `bson:"agency,omitempty" json:"agency,omitempty"`
	Number string `bson:"number,omitempty" json:"number,omitempty"`
	Ispb   string `bson:"ispb,omitempty" json:"ispb,omitempty"`
}

type PixPaymentModel struct {
	// Identificadores Obrigatórios
	Id           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	PixPaymentID string             `valid:"required" bson:"pix_payment_id" json:"pix_payment_id"`
	AccountId    string             `valid:"required" bson:"account_id" json:"account_id"`

	// Dados da Transação
	FromAccount      AccountInfo    `valid:"required" bson:"from_account" json:"from_account"`
	ToAccount        AccountInfo    `valid:"required" bson:"to_account" json:"to_account"`
	Amount           uint64         `valid:"required" bson:"amount" json:"amount"`
	Recurrence       RecurrenceType `valid:"required" bson:"recurrence" json:"recurrence"`
	Currency         string         `valid:"required" bson:"currency" json:"currency"`
	Kind             PixKind        `valid:"required" bson:"kind" json:"kind"`
	ScheduledDates   []time.Time    `valid:"required" bson:"scheduled_dates" json:"scheduled_dates"`
	TotalOccurrences int            `valid:"required" bson:"total_occurences" json:"total_occurences"`
	CurrentCount     int            `valid:"required" bson:"current_count" json:"current_count"`
}

type PixModel struct {
	// Identificadores Obrigatórios
	Id            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	PixId         string             `valid:"required" bson:"pix_id" json:"pix_id"`
	ParentId      string             `valid:"required" bson:"parent_id" json:"parent_id"`
	EndToEndId    string             `valid:"required" bson:"end_to_end_id" json:"end_to_end_id"`
	TransactionId string             `valid:"required" bson:"transaction_id" json:"transaction_id"`
	AccountId     string             `valid:"required" bson:"account_id" json:"account_id"`
	// Dados da Transação
	FromAccount   AccountInfo    `valid:"required" bson:"from_account" json:"from_account"`
	ToAccount     AccountInfo    `valid:"required" bson:"to_account" json:"to_account"`
	Amount        uint64         `valid:"required" bson:"amount" json:"amount"`
	ScheduledDate time.Time      `valid:"required" bson:"schedule_date" json:"schedule_date"`
	Currency      string         `valid:"required" bson:"currency" json:"currency"`
	Type          RecurrenceType `valid:"required" bson:"type" json:"type"`
	Kind          PixKind        `valid:"required" bson:"kind" json:"kind"`

	// Rastreabilidade Temporal (Obrigatório para APIX)
	CreatedAt  time.Time `valid:"required" bson:"created_at" json:"created_at"` // O momento exato em que a requisição bateu na sua API.
	StartedAt  time.Time `valid:"required" bson:"started_at" json:"started_at"`
	EndedAt    time.Time `valid:"required" bson:"ended_at" json:"ended_at"`
	SettledAt  time.Time `valid:"required" bson:"settled_at" json:"settled_at"` // O momento em que o débito/crédito foi confirmado no core bancário.
	DurationMs int64     `valid:"required" bson:"duration_ms" json:"duration_ms"`

	// Status e Auditoria
	Status     PixStatusType `valid:"required" bson:"status" json:"status"`
	LastError  string        `bson:"last_error,omitempty"`
	RetryCount int           `bson:"retry_count"`

	// Metadados do Sistema
	WorkflowID string `bson:"workflow_id"` // Vínculo direto com o Temporal
	WorkerID   string `bson:"worker_id"`   // Qual worker processou
}

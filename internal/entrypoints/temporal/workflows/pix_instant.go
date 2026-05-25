package workflows

import (
	"time"

	"github.com/google/uuid"
	"github.com/lucassimon/pixpayment/internal/domain/entities"
	"github.com/lucassimon/pixpayment/internal/entrypoints/temporal/activities"
	"go.mongodb.org/mongo-driver/bson"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func PixPaymentInstantWorkflow(ctx workflow.Context, pixpayment entities.PixPaymentModel) error {
	var act *activities.PixActivities
	start := workflow.Now(ctx)
	info := workflow.GetInfo(ctx)
	workflowID := info.WorkflowExecution.ID
	status := entities.Created
	lastError := ""
	end := workflow.Now(ctx)
	durationMs := end.Sub(start).Milliseconds()
	pix := entities.PixModel{
		PixId:         uuid.New().String(),
		AccountId:     pixpayment.AccountId,
		ParentId:      pixpayment.PixPaymentID,
		Currency:      pixpayment.Currency,
		EndToEndId:    "",
		TransactionId: "",
		FromAccount:   pixpayment.FromAccount,
		ToAccount:     pixpayment.ToAccount,
		Type:          pixpayment.Recurrence,
		Kind:          pixpayment.Kind,
		Amount:        pixpayment.Amount,
		ScheduledDate: pixpayment.ScheduledDates[0],
		StartedAt:     start,
		EndedAt:       start,
		SettledAt:     start,
		CreatedAt:     start,
		DurationMs:    durationMs,
		Status:        status,
		LastError:     "",
		RetryCount:    0,
		WorkflowID:    workflowID,
	}

	retryPolicy := &temporal.RetryPolicy{
		InitialInterval:    time.Second,
		BackoffCoefficient: 2.0,
		MaximumInterval:    time.Minute,
		MaximumAttempts:    3,
	}

	bdRetryPolicy := &temporal.RetryPolicy{
		InitialInterval:    time.Second,
		BackoffCoefficient: 4.0,
		MaximumAttempts:    10, // Tenta 5 vezes antes de desistir
	}

	mongoOptions := workflow.ActivityOptions{
		StartToCloseTimeout: time.Second * 20,
		RetryPolicy:         bdRetryPolicy,
	}

	// 1. Configuração de Timeout: Pix instantâneo não pode demorar
	defaultOptions := workflow.ActivityOptions{
		StartToCloseTimeout: time.Second * 10,
		RetryPolicy:         retryPolicy,
	}
	ctx = workflow.WithActivityOptions(ctx, defaultOptions)
	ctxMongo := workflow.WithActivityOptions(ctx, mongoOptions)

	// Busca a conta pelo accountId
	err := workflow.ExecuteActivity(ctxMongo, act.GetAccount, pix).Get(ctxMongo, nil)
	// ÚNICO DEFER para limpeza/finalização em caso de erro
	defer func() {
		if err != nil {
			end := workflow.Now(ctx)
			updateData := bson.M{
				"status":     entities.Failed,
				"ended_at":   end,
				"duration":   end.Sub(start).Milliseconds(),
				"last_error": err.Error(),
			}
			_ = workflow.ExecuteActivity(ctxMongo, act.UpdatePixActivity, pix.PixId, updateData).Get(ctx, nil)
			_ = workflow.ExecuteActivity(ctxMongo, act.LogFailureActivity, pix).Get(ctx, nil)
			_ = workflow.ExecuteActivity(ctxMongo, act.PushNotificationActivity, pix).Get(ctx, nil)
		}
	}()

	if err != nil {
		return err // Workflow encerra se falhar aqui
	}

	// Registro Inicial no Mongo
	err = workflow.ExecuteActivity(ctxMongo, act.SavePixActivity, pix).Get(ctxMongo, nil)
	if err != nil {
		return err // Workflow encerra se falhar aqui
	}

	switch pix.Kind {
	case entities.TaxId, entities.Cnpj, entities.Email, entities.Random:
		if err = workflow.ExecuteActivity(ctx, act.CheckKey, pix).Get(ctx, nil); err != nil {
			return err
		}
	default:
		workflow.GetLogger(ctx).Info("Não é pix por chave")
	}

	if err = workflow.ExecuteActivity(ctx, act.AntifraudActivity, pix).Get(ctx, nil); err != nil {
		workflow.ExecuteActivity(ctx, act.CompensateAntifraudActivity, pix).Get(ctx, nil)
		return err
	}

	if err = workflow.ExecuteActivity(ctx, act.DebitAccountActivity, pix).Get(ctx, nil); err != nil {
		// Se debitar e falhar depois, compensamos o débito
		_ = workflow.ExecuteActivity(ctx, act.CompensateDebitActivity, pix).Get(ctx, nil)
		return err
	}

	if err = workflow.ExecuteActivity(ctx, act.ExecutePixTransferActivity, pix).Get(ctx, nil); err != nil {
		_ = workflow.ExecuteActivity(ctx, act.CompensateDebitActivity, pix).Get(ctx, nil)
		return err
	}

	// Sucesso Final
	end = workflow.Now(ctx)
	durationMs = end.Sub(start).Milliseconds()
	status = entities.Completed
	lastError = ""
	updateData := bson.M{
		"status":      status,
		"ended_at":    end,
		"duration_ms": durationMs,
		"last_error":  lastError,
	}
	_ = workflow.ExecuteActivity(ctxMongo, act.UpdatePixActivity, pix.PixId, updateData).Get(ctxMongo, nil)

	return nil
}

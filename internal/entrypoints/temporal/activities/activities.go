package activities

import (
	"context"
	"errors"

	"github.com/lucassimon/pixpayment/internal/domain/entities"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.temporal.io/sdk/activity"
)

type PixActivities struct {
	DB *mongo.Collection
}

func (a *PixActivities) GetAccount(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Get Account")

	return nil

	// return errors.New("some error")
}

func (a *PixActivities) CheckKey(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Check Key")

	return errors.New("some error")
}

func (a *PixActivities) CheckBalance(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Check Balance")

	return errors.New("some error")
}

func (a *PixActivities) CheckDailyLimits(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Check  Daily Limits ")

	return errors.New("some error")
}

func (a *PixActivities) CheckNightLimits(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Check  Daily Limits ")

	return errors.New("some error")
}

func (a *PixActivities) GetExternalKeyActivity(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Get External Key")

	return errors.New("some error")
}

func (a *PixActivities) SavePixActivity(ctx context.Context, pix entities.PixModel) error {
	// workerID := activity.GetInfo(ctx).WorkerID
	// pix.WorkerID = workerID
	info := activity.GetInfo(ctx)
	attempt := info.Attempt
	pix.RetryCount = int(attempt) - 1
	logger := activity.GetLogger(ctx)
	logger.Info("Call antifraud ")

	return nil
}

func (a *PixActivities) AntifraudActivity(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	// logger.Info("Call antifraud")

	logger.Info("Simulate failure in antifraud ")
	return errors.New("some error")
	// return nil
}

func (a *PixActivities) CompensateAntifraudActivity(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Simulate failure to trigger compensate antifraud. ReferenceId")

	return errors.New("some error")
}

func (a *PixActivities) DebitAccountActivity(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Simulate failure in debit account")

	return errors.New("some error")
}

func (a *PixActivities) CompensateDebitActivity(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Simulate failure to trigger compensate debit. ReferenceId")

	return errors.New("some error")
}

func (a *PixActivities) RendimentoOrderPaymentActivity(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Simulate failure in pix transfer. ReferenceId")

	return errors.New("some error")
}

func (a *PixActivities) RendimentoOrderPaymentStatusActivity(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Simulate failure in pix transfer. ReferenceId")

	return errors.New("some error")
}

func (a *PixActivities) PushNotificationActivity(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Simulate failure in push notification")

	return nil

	// return errors.New("some error")
}

func (a *PixActivities) UpdatePixActivity(ctx context.Context, id string, updateData bson.M) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Simulate failure in push notification")

	return nil

	// return errors.New("some error")
}

func (a *PixActivities) LogFailureActivity(ctx context.Context) error {
	logger := activity.GetLogger(ctx)
	logger.Info("Simulate failure in push notification")

	return nil

	// return errors.New("some error")
}

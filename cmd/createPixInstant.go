/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/lucassimon/pixpayment/internal/domain/entities"
	tem "github.com/lucassimon/pixpayment/internal/entrypoints/temporal"
	wflow "github.com/lucassimon/pixpayment/internal/entrypoints/temporal/workflows"
	"github.com/lucassimon/pixpayment/internal/infra/adapters"
	"github.com/spf13/cobra"
	"go.temporal.io/sdk/client"
)

var accountId string
var toPixKind string
var toPixValue string
var value uint64

// pixPaymentCmd represents the pixPayment command
var pixInstantCmd = &cobra.Command{
	Use:   "pixInstant",
	Short: "Pix de saida instantaneo",
	Long: `
		Pix de saida instantaneo
    `,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("pix instant payment called")
		// mongoUri := os.Getenv("TRANSACTIONS_MONGO_URI")
		mongoUri := "mongodb://localhost:27017"

		mongoPort, err := adapters.NewMongoAdapter(context.Background(), mongoUri)

		if err != nil {
			log.Fatalf("Falha ao inicializar o adaptador mongo: %v", err)
		}

		// Cria o cliente com o contexto
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		defer func() {
			if err = mongoPort.Disconnect(ctx); err != nil {
				log.Fatal(err)
			}
		}()

		temporalClient, err := client.Dial(client.Options{
			HostPort:  "localhost:7233",
			Namespace: "default",
		})

		if err != nil {
			log.Fatalln("unable to create Temporal client", err)
		}
		defer temporalClient.Close()

		var pixType entities.RecurrenceType = entities.Instant

		now := time.Now()
		fromAccount := entities.AccountInfo{
			Type:   "BANK_ACCOUNT",
			Value:  "000.111.222-33",
			Agency: "0001",
			Ispb:   "999641",
		}
		toAccount := entities.AccountInfo{
			Type:  toPixKind,
			Value: toPixValue,
		}
		pix := entities.PixPaymentModel{
			PixPaymentID:     uuid.New().String(),
			AccountId:        accountId,
			FromAccount:      fromAccount,
			ToAccount:        toAccount,
			Amount:           value,
			Recurrence:       pixType,
			Currency:         "BRL",
			Kind:             entities.TaxId,
			TotalOccurrences: 1,
			ScheduledDates:   []time.Time{now},
		}

		// mongoClient, _ := mongoPort.GetClient()
		// pixpaymentCollection := mongoClient.Database("pixpayment").Collection("pixpayment")

		// pixPaymentSvc := services.NewPixPaymentService(pixpaymentCollection)
		// uc := pixPayment.CreatePixPaymentUseCase(pixPaymentSvc)
		// uc.execute(context.Background(), pix)

		scheduleID := pix.PixPaymentID
		workflowID := fmt.Sprintf("pix-instant-workflow-%s", scheduleID)

		we, err := temporalClient.ExecuteWorkflow(
			context.Background(),
			client.StartWorkflowOptions{
				ID:        workflowID,
				TaskQueue: tem.PixPaymentInstantTaskQueue,
			},
			wflow.PixPaymentInstantWorkflow,
			pix,
		)

		if err != nil {
			log.Fatalln("error starting TransferMoney workflow", err)
		}

		log.Printf(
			"\nWorkflowID: %s \n",
			we.GetID(),
		)
	},
}

func init() {
	createCmd.AddCommand(pixInstantCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// pixScheduledCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// pixScheduledCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")

	pixInstantCmd.Flags().StringVarP(&accountId, "account", "a", "6895641498d02b16d3ad8fb9", "Conta do cliente")
	pixInstantCmd.Flags().StringVarP(&toPixKind, "kind", "t", "78945612333", "Chave")
	pixInstantCmd.Flags().StringVarP(&toPixValue, "key", "k", "PIX_TAX_ID", "Valor da Chave")
	pixInstantCmd.Flags().Uint64VarP(&value, "amount", "v", 20050, "Valor")

}

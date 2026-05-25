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
	"github.com/spf13/cobra"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.temporal.io/sdk/client"
)

// pixPaymentCmd represents the pixPayment command
var pixInstantCmd = &cobra.Command{
	Use:   "pixInstant",
	Short: "Pix de saida instantaneo",
	Long: `
		Pix de saida instantaneo
    `,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("pix instant payment called")

		c, err := client.Dial(client.Options{
			HostPort:  "localhost:7233",
			Namespace: "default",
		})

		if err != nil {
			log.Fatalln("unable to create Temporal client", err)
		}
		defer c.Close()

		var pixType entities.RecurrenceType = entities.Instant

		now := time.Now()
		fromAccount := entities.AccountInfo{
			Type:   "BANK_ACCOUNT",
			Value:  "000.111.222-33",
			Agency: "0001",
			Ispb:   "999641",
		}
		toAccount := entities.AccountInfo{
			Type:  "PIX_KEY",
			Value: "789.456.123-33",
		}
		pix := entities.PixPaymentModel{
			PixPaymentID:     uuid.New().String(),
			AccountId:        primitive.NewObjectID().Hex(),
			FromAccount:      fromAccount,
			ToAccount:        toAccount,
			Amount:           15050,
			Recurrence:       pixType,
			Currency:         "BRL",
			Kind:             entities.TaxId,
			TotalOccurrences: 1,
			ScheduledDates:   []time.Time{now},
		}

		scheduleID := pix.PixPaymentID
		workflowID := fmt.Sprintf("pix-instant-workflow-%s", scheduleID)

		we, err := c.ExecuteWorkflow(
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
}

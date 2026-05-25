/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"log"

	tem "github.com/lucassimon/pixpayment/internal/entrypoints/temporal"
	act "github.com/lucassimon/pixpayment/internal/entrypoints/temporal/activities"
	wflow "github.com/lucassimon/pixpayment/internal/entrypoints/temporal/workflows"
	"github.com/spf13/cobra"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

// pixScheduledWorkerCmd represents the pixScheduledWorker command
var pixInstantPaymentWorkerCmd = &cobra.Command{
	Use:   "pix-instant-payment",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("pixpaymentWorker called")

		c, err := client.Dial(client.Options{
			HostPort:  "localhost:7233",
			Namespace: "default",
		})
		if err != nil {
			log.Fatalln("unable to create Temporal client", err)
		}
		defer c.Close()

		// This worker hosts both Workflow and Activity functions
		wk := worker.New(
			c, tem.PixPaymentInstantTaskQueue,
			worker.Options{MaxConcurrentActivityExecutionSize: 1000},
		)
		wk.RegisterWorkflow(wflow.PixPaymentInstantWorkflow)

		activities := &act.PixActivities{DB: nil}
		wk.RegisterActivity(activities)

		// wk.RegisterActivity(activities.SavePixActivity)
		// wk.RegisterActivity(activities.GetAccount)
		// wk.RegisterActivity(activities.CheckKey)
		// wk.RegisterActivity(activities.CheckBalance)
		// wk.RegisterActivity(activities.CheckDailyLimits)
		// wk.RegisterActivity(activities.CheckNightLimits)
		// wk.RegisterActivity(activities.GetExternalKeyActivity)
		// wk.RegisterActivity(activities.AntifraudActivity)
		// wk.RegisterActivity(activities.CompensateAntifraudActivity)
		// wk.RegisterActivity(activities.DebitAccountActivity)
		// wk.RegisterActivity(activities.CompensateDebitActivity)
		// wk.RegisterActivity(activities.ExecutePixTransferActivity)
		// wk.RegisterActivity(activities.UpdatePixActivity)
		// wk.RegisterActivity(activities.LogFailureActivity)
		// wk.RegisterActivity(activities.PushNotificationActivity)

		// Start listening to the Task Queue
		err = wk.Run(worker.InterruptCh())
		if err != nil {
			log.Fatalln("unable to start Worker", err)
		}

		fmt.Println("Worker started")
	},
}

func init() {
	workerCmd.AddCommand(pixInstantPaymentWorkerCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// pixScheduledWorkerCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// pixScheduledWorkerCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

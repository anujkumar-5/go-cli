package cmd

import (
	"fmt"
	"strconv"

	"github.com/anujkumar/taskctl/internal/storage"
	"github.com/spf13/cobra"
)

var (
	updateStatus      string
	updatePriority    string
	updateDescription string
	updateDueDate     string
)

var updateCmd = &cobra.Command{
	Use:   "update [task-id]",
	Short: "Update an existing task",
	Long:  `Update task properties like status, priority, description, or due date.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			return fmt.Errorf("failed to initialize storage: %w", err)
		}

		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task ID: %s", args[0])
		}

		hasUpdates := false

		if cmd.Flags().Changed("status") {
			hasUpdates = true
		}

		if cmd.Flags().Changed("priority") {
			hasUpdates = true
		}

		if cmd.Flags().Changed("description") {
			hasUpdates = true
		}

		if cmd.Flags().Changed("due") {
			hasUpdates = true
		}

		if !hasUpdates {
			fmt.Println("No updates specified")
			return nil
		}

		err = store.UpdateTask(id, updateStatus, updatePriority, updateDescription, updateDueDate, 
			cmd.Flags().Changed("status"), 
			cmd.Flags().Changed("priority"),
			cmd.Flags().Changed("description"),
			cmd.Flags().Changed("due"))
		
		if err != nil {
			return fmt.Errorf("failed to update task: %w", err)
		}

		fmt.Printf("Task %d updated successfully\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)

	updateCmd.Flags().StringVar(&updateStatus, "status", "", "update task status")
	updateCmd.Flags().StringVar(&updatePriority, "priority", "", "update task priority")
	updateCmd.Flags().StringVar(&updateDescription, "description", "", "update task description")
	updateCmd.Flags().StringVar(&updateDueDate, "due", "", "update due date")
}

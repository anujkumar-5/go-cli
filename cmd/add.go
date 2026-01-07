package cmd

import (
	"fmt"
	"strings"

	"github.com/anujkumar/taskctl/internal/storage"
	"github.com/anujkumar/taskctl/internal/task"
	"github.com/spf13/cobra"
)

var (
	priority string
	tags     []string
	dueDate  string
)

var addCmd = &cobra.Command{
	Use:   "add [task description]",
	Short: "Add a new task",
	Long:  `Add a new task to your task list with optional priority, tags, and due date.`,
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			return fmt.Errorf("failed to initialize storage: %w", err)
		}

		description := strings.Join(args, " ")
		
		if len(description) == 0 {
			return fmt.Errorf("task description cannot be empty")
		}

		t := task.Task{
			Description: description,
			Priority:    priority,
			Tags:        tags,
			DueDate:     dueDate,
			Status:      "pending",
		}

		if err := store.AddTask(&t); err != nil {
			return fmt.Errorf("failed to add task: %w", err)
		}

		fmt.Printf("Task added successfully: %s\n", t.Description)
		
		if verbose {
			fmt.Printf("ID: %d\n", t.ID)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().StringVarP(&priority, "priority", "p", "", "task priority")
	addCmd.Flags().StringSliceVarP(&tags, "tags", "t", []string{}, "task tags (comma-separated)")
	addCmd.Flags().StringVarP(&dueDate, "due", "d", "", "due date")
}

package cmd

import (
	"fmt"
	"strings"

	"github.com/anujkumar/taskctl/internal/storage"
	"github.com/spf13/cobra"
)

var (
	filterStatus   string
	filterPriority string
	filterTags     []string
	sortBy         string
	limit          int
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks",
	Long:  `List all tasks with optional filtering and sorting.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := storage.NewStore()
		if err != nil {
			return fmt.Errorf("failed to initialize storage: %w", err)
		}

		tasks, err := store.GetTasks()
		if err != nil {
			return fmt.Errorf("failed to retrieve tasks: %w", err)
		}

		filtered := tasks
		if filterStatus != "" {
			var temp []storage.Task
			for _, t := range filtered {
				if t.Status == filterStatus {
					temp = append(temp, t)
				}
			}
			filtered = temp
		}

		if filterPriority != "" {
			var temp []storage.Task
			for _, t := range filtered {
				if t.Priority == filterPriority {
					temp = append(temp, t)
				}
			}
			filtered = temp
		}

		if len(filterTags) > 0 {
			var temp []storage.Task
			for _, t := range filtered {
				for _, ft := range filterTags {
					for _, tt := range t.Tags {
						if tt == ft {
							temp = append(temp, t)
							goto nextTask
						}
					}
				}
			nextTask:
			}
			filtered = temp
		}

		if sortBy == "relevance" {
			sortByPriority(filtered)
		} else if sortBy == "date" {
			sortByDate(filtered)
		} else if sortBy != "" {
			if verbose {
				fmt.Printf("Unknown sort option: %s, using default\n", sortBy)
			}
		}

		if limit > 0 && len(filtered) > limit {
			filtered = filtered[:limit]
		}

		// Display tasks
		if len(filtered) == 0 {
			fmt.Println("No tasks found")
			return nil
		}

		for _, t := range filtered {
			displayTask(t)
		}

		return nil
	},
}

func displayTask(t storage.Task) {
	fmt.Printf("[%d] %s", t.ID, t.Description)
	
	if t.Priority != "" {
		fmt.Printf(" (Priority: %s)", t.Priority)
	}
	
	if len(t.Tags) > 0 {
		fmt.Printf(" [%s]", strings.Join(t.Tags, ", "))
	}
	
	if t.Status != "pending" {
		fmt.Printf(" - Status: %s", t.Status)
	}
	
	if verbose && t.DueDate != "" {
		fmt.Printf(" - Due: %s", t.DueDate)
	}
	
	fmt.Println()
}

func sortByPriority(tasks []storage.Task) {
	priorityOrder := map[string]int{
		"critical": 0,
		"high":     1,
		"medium":   2,
		"low":      3,
		"":         4,
	}
	
	for i := 0; i < len(tasks); i++ {
		for j := i + 1; j < len(tasks); j++ {
			pi := priorityOrder[tasks[i].Priority]
			pj := priorityOrder[tasks[j].Priority]
			if pi > pj {
				tasks[i], tasks[j] = tasks[j], tasks[i]
			}
		}
	}
}

func sortByDate(tasks []storage.Task) {
	for i := 0; i < len(tasks); i++ {
		for j := i + 1; j < len(tasks); j++ {
			if tasks[i].DueDate > tasks[j].DueDate {
				tasks[i], tasks[j] = tasks[j], tasks[i]
			}
		}
	}
}

func init() {
	rootCmd.AddCommand(listCmd)

	listCmd.Flags().StringVar(&filterStatus, "status", "", "filter by status")
	listCmd.Flags().StringVar(&filterPriority, "priority", "", "filter by priority")
	listCmd.Flags().StringSliceVar(&filterTags, "tags", []string{}, "filter by tags")
	listCmd.Flags().StringVar(&sortBy, "sort", "", "sort results by: relevance, date")
	listCmd.Flags().IntVar(&limit, "limit", 0, "limit number of results")
}

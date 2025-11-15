/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/joshuakinkade/cu/clickup"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "print a list of tasks",
	Long: `list prints a list of tasks. By default it will print your tasks (
	based on authentication token) for the current sprint.
	`,
	Run: func(cmd *cobra.Command, args []string) {
		sprint, err := getCurrentSprint()
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Printf("%v\n", sprint.Name)
		}

		tasks, err := clickup.NewClient().GetTasks(sprint.ID)
		if err != nil {
			fmt.Println(err)
		} else {
			m := groupTasks(tasks)
			for s, tl := range m {
				hs := lipgloss.NewStyle().Bold(true)
				h := hs.Render(s.Status)
				fmt.Println(h)
				ls := lipgloss.NewStyle().PaddingLeft(4)
				for _, t := range tl {
					var inits []string
					for _, a := range t.Assignees {
						inits = append(inits, a.Initials)
					}
					li := ls.Render(t.Name)
					fmt.Println(li)
				}
			}
		}
	},
}

// getCurrentSprint fetches the sprints in the sprint folder and returns the one
// that is current based on start and due dates. It assumes that the sprint
// dates don't overlap.
// TODO: consider moving this into clickup client
func getCurrentSprint() (clickup.List, error) {
	sprints, err := clickup.NewClient().GetLists(viper.GetString("sprint_folder"))
	if err != nil {
		return clickup.List{}, err
	}
	now := time.Now()
	for _, sprint := range sprints {
		if time.Time(sprint.StartDate).Before(now) && time.Time(sprint.DueDate).After(now) {
			return sprint, nil
		}
	}
	return clickup.List{}, nil
}

type statusMap map[clickup.Status][]clickup.Task

// groupTasks groups tasks by their status.
func groupTasks(tasks []clickup.Task) statusMap {
	m := make(statusMap)
	for _, t := range tasks {
		m[t.Status] = append(m[t.Status], t)
	}
	return m
}

func init() {
	rootCmd.AddCommand(listCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// listCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// listCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/oschrenk/arbol/internal/config"
	"github.com/spf13/cobra"
)

type jsonListRepo struct {
	ID   string `json:"id"`
	Path string `json:"path"`
	URL  string `json:"url"`
}

var listCmd = &cobra.Command{
	Use:   "list [path]",
	Short: "List configured repositories as JSON",
	Long: `List configured repositories with their id, path and remote URL as JSON.

Reads the config only and runs no git command, so repos that are not
cloned yet are included.

Examples:
  arbol list                   # all repos in the account
  arbol list work.backend      # repos under work.backend
  arbol list --account spare   # use specific account`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		account, accountName, err := getAccount()
		if err != nil {
			return err
		}

		pathFilter := ""
		if len(args) > 0 {
			pathFilter = args[0]
		}

		repos := account.GetRepos(pathFilter)
		if len(repos) == 0 {
			if pathFilter != "" {
				return fmt.Errorf("no repos found matching '%s' in account '%s'", pathFilter, accountName)
			}
			return fmt.Errorf("no repos configured in account '%s'", accountName)
		}

		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(listRepos(repos))
	},
	ValidArgsFunction: completeRepoPath,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

// listRepos maps repos to their JSON entries, sorted by id like status.
func listRepos(repos []config.RepoWithPath) []jsonListRepo {
	result := make([]jsonListRepo, 0, len(repos))
	for _, repo := range repos {
		result = append(result, jsonListRepo{
			ID:   repo.Path + "." + repo.Name,
			Path: repo.FullPath,
			URL:  repo.Repo.URL,
		})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

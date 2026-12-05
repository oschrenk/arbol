package commands

import (
	"reflect"
	"testing"

	"github.com/oschrenk/arbol/internal/config"
)

func TestListRepos(t *testing.T) {
	account := &config.Account{
		Root: "/root",
		Repos: map[string][]config.Repo{
			"work":         {{URL: "git@github.com:org/zeta.git"}},
			"work.backend": {{URL: "git@github.com:org/api.git", Name: "service"}},
			"personal":     {{URL: "https://github.com/me/dotfiles.git"}},
		},
	}

	got := listRepos(account.GetRepos(""))
	want := []jsonListRepo{
		{ID: "personal.dotfiles", Path: "/root/personal/dotfiles", URL: "https://github.com/me/dotfiles.git"},
		{ID: "work.backend.service", Path: "/root/work/backend/service", URL: "git@github.com:org/api.git"},
		{ID: "work.zeta", Path: "/root/work/zeta", URL: "git@github.com:org/zeta.git"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("listRepos() =\n%+v\nwant\n%+v", got, want)
	}
}

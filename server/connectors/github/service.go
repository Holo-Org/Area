package github

import "area/server/catalogue"

// Service is what the catalogue says about GitHub.
func Service() catalogue.Service {
	return catalogue.Service{
		ID:          "github",
		Name:        catalogue.Verbatim("GitHub"),
		Description: catalogue.Localized{English: "Code hosting and pull requests.", French: "Hébergement de code et pull requests."},
		Provider:    "github",
		Actions: []catalogue.Action{{
			ID:   ReviewRequestedID,
			Name: catalogue.Localized{English: "Review requested on a pull request", French: "Relecture demandée sur une pull request"},
			Description: catalogue.Localized{
				English: "A review is requested on a pull request of a repository. It is checked about once a minute.",
				French:  "Une relecture est demandée sur une pull request d'un dépôt. Elle est vérifiée environ une fois par minute.",
			},
			Params: []catalogue.Param{{
				ID:       "repository",
				Label:    catalogue.Localized{English: "Repository", French: "Dépôt"},
				Kind:     catalogue.Text,
				Required: true,
			}},
			Keys: []catalogue.Key{
				{
					ID:       "requested_reviewer",
					Label:    catalogue.Localized{English: "Requested reviewer", French: "Relecteur demandé"},
					Kind:     catalogue.Text,
					Presence: catalogue.Maybe, // a request for a team's review has none
				},
				{
					ID:       "pr_title",
					Label:    catalogue.Localized{English: "Pull request title", French: "Titre de la pull request"},
					Kind:     catalogue.Text,
					Presence: catalogue.Always,
				},
				{
					ID:       "pr_url",
					Label:    catalogue.Localized{English: "Pull request link", French: "Lien de la pull request"},
					Kind:     catalogue.URL,
					Presence: catalogue.Always,
				},
			},
		}},
	}
}

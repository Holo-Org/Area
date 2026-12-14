package workflow_test

import (
	"testing"

	"area/server/catalogue"
	"area/server/workflow"
)

func both(s string) catalogue.Localized { return catalogue.Localized{English: s, French: s + " (fr)"} }

func key(id string, kind catalogue.Kind, presence catalogue.Presence) catalogue.Key {
	return catalogue.Key{ID: id, Label: both(id), Kind: kind, Presence: presence}
}

func param(id string, kind catalogue.Kind, required, keyPaths bool) catalogue.Param {
	return catalogue.Param{ID: id, Label: both(id), Kind: kind, Required: required, KeyPaths: keyPaths}
}

func destination(id string) catalogue.Param {
	return catalogue.Param{ID: id, Label: both(id), Kind: catalogue.Text, Required: true, Destination: true}
}

func action(id string, params []catalogue.Param, keys ...catalogue.Key) catalogue.Action {
	return catalogue.Action{ID: id, Name: both(id), Description: both(id), Params: params, Keys: keys}
}

func reaction(id string, params []catalogue.Param, keys ...catalogue.Key) catalogue.REAction {
	return catalogue.REAction{ID: id, Name: both(id), Description: both(id), Params: params, Keys: keys}
}

func service(id string, actions []catalogue.Action, reactions []catalogue.REAction) catalogue.Service {
	return catalogue.Service{ID: id, Name: both(id), Description: both(id), Actions: actions, REActions: reactions}
}

const (
	always = catalogue.Always
	maybe  = catalogue.Maybe
)

func registry(t *testing.T) *catalogue.Registry {
	t.Helper()
	text, long, date := catalogue.Text, catalogue.LongText, catalogue.Date
	repo := []catalogue.Param{param("repository", text, true, false)}
	reg, err := catalogue.New(
		service("github", []catalogue.Action{
			action("github.review_requested", repo,
				key("title", text, always), key("url", catalogue.URL, always),
				key("author", text, always), key("reviewer", text, always)),
			action("github.ci_failing", repo,
				key("branch", text, always), key("workflow_name", text, always),
				key("run_url", catalogue.URL, always), key("commit_sha", text, always),
				key("author", text, always)),
			action("github.issue_assigned", repo,
				key("title", text, always), key("url", catalogue.URL, always),
				key("comments", catalogue.Number, always), key("milestone_due_on", date, maybe)),
		}, []catalogue.REAction{
			reaction("github.create_issue",
				[]catalogue.Param{destination("repository"), param("title", text, true, true), param("body", long, false, true)},
				key("url", catalogue.URL, always)),
		}),
		service("discord", nil, []catalogue.REAction{
			reaction("discord.post_message",
				[]catalogue.Param{destination("channel"), param("content", long, false, true)}),
		}),
		service("todoist", nil, []catalogue.REAction{
			reaction("todoist.create_task", []catalogue.Param{
				param("content", text, true, true), param("description", long, false, true),
				param("due", date, false, true), param("reminder", catalogue.DateTime, false, true),
				destination("project"),
			}),
		}),
		service("gcal", []catalogue.Action{
			action("gcal.event_soon", []catalogue.Param{param("calendar", text, true, false)},
				key("title", text, always), key("start", catalogue.DateTime, always), key("location", text, maybe)),
		}, nil),
		service("gmail", []catalogue.Action{
			action("gmail.mail_received", nil,
				key("subject", text, always), key("sender", text, always), key("message_id", text, always),
				key("month", text, always), key("attachment", catalogue.File, maybe)),
		}, []catalogue.REAction{
			reaction("gmail.label", []catalogue.Param{param("message", text, true, true), param("label", text, true, false)}),
		}),
		service("drive", nil, []catalogue.REAction{
			reaction("drive.upload_file",
				[]catalogue.Param{destination("parent"), param("folder_name", text, true, true), param("file", catalogue.File, true, true)},
				key("url", catalogue.URL, always)),
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func ptr(s string) *string { return &s }

type settings = map[string]string

func post(content string) workflow.Reaction {
	return workflow.Reaction{REAction: "discord.post_message", Settings: settings{"channel": "C1", "content": content}}
}

func task(content string, more ...string) workflow.Reaction {
	s := settings{"content": content}
	for i := 0; i+1 < len(more); i += 2 {
		s[more[i]] = more[i+1]
	}
	return workflow.Reaction{REAction: "todoist.create_task", Settings: s}
}

func issue(title, body string) workflow.Reaction {
	return workflow.Reaction{REAction: "github.create_issue", Settings: settings{"repository": "area", "title": title, "body": body}}
}

func equals(keyPath, value string) workflow.Comparison {
	return workflow.Comparison{KeyPath: keyPath, Comparison: "text.equals", Value: ptr(value)}
}

func present(keyPath string) workflow.Comparison {
	return workflow.Comparison{KeyPath: keyPath, Comparison: "any.is_present"}
}

func ciFailing() workflow.Trigger {
	return workflow.Trigger{Action: "github.ci_failing", Settings: settings{"repository": "area"}}
}

func brokenMain() workflow.Workflow {
	return workflow.Workflow{
		Trigger: ciFailing(),
		Condition: &workflow.Condition{
			Connective:  workflow.All,
			Comparisons: []workflow.Comparison{equals("{{ trigger.branch }}", "main")},
			Then: []workflow.Reaction{
				issue("{{ trigger.workflow_name }}", "{{ trigger.run_url }} {{ trigger.commit_sha }}"),
				post("main is broken: {{ node_2.url }}"),
			},
			Else: []workflow.Reaction{post("{{ trigger.branch }} {{ trigger.author }} {{ trigger.run_url }}")},
		},
	}
}

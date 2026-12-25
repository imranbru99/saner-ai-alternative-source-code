// Package app contains the product modules.
package app

import "github.com/imranbru99/saner-ai-alternative-source-code/internal/platform"

// Brand is the product description used on every page.
var Brand = platform.Brand{
	Name: "Quietdesk", Tagline: "Empty your head. Keep the day.",
	Description: "Quietdesk is a self-hosted personal assistant for busy minds. Write everything down in one box, let it sort tasks, events, reminders and notes, and get a day plan that fits the hours you have.",
	Repo:        "https://github.com/imranbru99/saner-ai-alternative-source-code",
	Features: []platform.Feature{
		{Icon: "mail", Title: "One box for everything", Text: "Write as you think. Dates, times, lengths and urgency are recognised, and you check the result before it is saved."},
		{Icon: "clock", Title: "A day that fits", Text: "Tasks are placed around your events by deadline, priority and length. What does not fit is shown, not hidden."},
		{Icon: "bolt", Title: "One thing at a time", Text: "Focus mode shows a single task and a timer. Every session is counted in your week."},
		{Icon: "file", Title: "Notes that find each other", Text: "Related notes appear next to the one you are reading."},
		{Icon: "chat", Title: "Ask your notes", Text: "Questions are answered from what you wrote, with a link to each source."},
		{Icon: "bell", Title: "Reminders and calendar feed", Text: "Get a reminder in the app or by email, and follow your plan from any calendar app."},
	},
	FAQ: []platform.QA{
		{Q: "Does it need a language model?", A: "No. Sorting, planning, reminders and note search follow built-in rules. A connected model sorts free text better and writes full answers."},
		{Q: "Who can see my notes?", A: "Notes, tasks and events belong to the workspace, so invited members see them. Your day plan, captures, questions and focus sessions are yours alone."},
		{Q: "How is the day planned?", A: "Overdue and due tasks first, then priority. Demanding tasks go to the half of the day in which you concentrate best, and there is a pause after each block."},
		{Q: "Can I see the plan in my calendar app?", A: "Yes. Quietdesk gives you a private address that calendar apps can subscribe to. It does not write to other calendars."},
		{Q: "Is Quietdesk the same as Saner.AI?", A: "No. It is an independent project with its own code and has no connection to the company behind Saner.AI."},
	},
	Plans: []platform.Plan{
		{Key: "free", Name: "Pocket", Blurb: "For trying it out.", Limits: map[string]int64{"asks": 100, "seats": 1, "notes": 100}, Perks: []string{"100 notes", "100 questions and captures a month", "Day plan and reminders", "1 seat"}},
		{Key: "plus", Name: "Desk", Blurb: "For daily use.", Price: 900, Limits: map[string]int64{"asks": 3000, "seats": 5, "notes": 10000}, Perks: []string{"10,000 notes", "3,000 questions and captures a month", "Calendar feed", "5 seats"}},
		{Key: "team", Name: "Room", Blurb: "For teams that share notes.", Price: 3900, Limits: map[string]int64{"asks": -1, "seats": 50, "notes": -1}, Perks: []string{"Unlimited notes", "Unlimited questions", "50 seats", "API access for every member"}},
	},
	Nav: []platform.NavItem{
		{Href: "/app/capture", Label: "Capture", Icon: "mail", Min: "editor"}, {Href: "/app/tasks", Label: "Tasks", Icon: "check", Min: "viewer"}, {Href: "/app/events", Label: "Events", Icon: "clock", Min: "viewer"}, {Href: "/app/reminders", Label: "Reminders", Icon: "bell", Min: "viewer"},
		{Href: "/app/notes", Label: "Notes", Icon: "file", Min: "viewer"}, {Href: "/app/ask", Label: "Ask", Icon: "chat", Min: "editor"}, {Href: "/app/week", Label: "Week", Icon: "chart", Min: "viewer"}, {Href: "/app/planner", Label: "Planner", Icon: "gear", Min: "viewer"},
	},
	Metrics: map[string]string{"asks": "questions and captures"},
	Post: platform.Post{Title: "A plan that fits in the day", Summary: "Count the hours before you fill them.",
		Body: "A list of fourteen things for Tuesday is a wish. By noon it has turned into a reproach.\n\nTake the hours you really have and remove meetings, meals and the quarter hours between them. What remains is often three or four hours. Fill two thirds of it and leave the rest free, because something will happen.\n\nWhat does not fit has to go somewhere else now, while you still choose freely. Quietdesk tells you what is left over. It does not make the day any longer, and no program can."},
	About:     []string{"Most planning tools ask you to be organised before they help. Quietdesk starts with the mess and does the sorting.", "It keeps one rule: a plan must fit in the day. If it does not, you are told what is left over."},
	DocsIntro: "Send text to the capture box, read the day plan, ask your notes and manage every module.",
}

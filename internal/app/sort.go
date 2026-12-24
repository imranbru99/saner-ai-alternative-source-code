package app

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Item is one thing found in captured text.
type Item struct {
	Kind     string `json:"kind"` // task, event, reminder, note
	Title    string `json:"title"`
	Day      string `json:"day"` // 2006-01-02
	At       string `json:"at"`  // 15:04
	Minutes  int64  `json:"minutes"`
	Priority string `json:"priority"`
}

var (
	kinds    = []string{"task", "event", "reminder", "note"}
	bulletRe = regexp.MustCompile(`^\s*(?:[-*•]|\d+[.)])\s+`)
	noteRe   = regexp.MustCompile(`(?i)^\s*(?:note|idea)\s*:\s*`)
	remindRe = regexp.MustCompile(`(?i)^\s*(?:please\s+)?remind me\s+(?:to\s+|about\s+)?`)
	todoRe   = regexp.MustCompile(`(?i)^\s*(?:todo|task|i need to|i have to|need to|have to|don't forget to)\s*:?\s+`)
	lead     = `(?i)(?:\b(?:by|on|due|before|this|next|until)\s+)*`
	relRe    = regexp.MustCompile(lead + `\b(today|tonight|tomorrow)\b`)
	weekRe   = regexp.MustCompile(lead + `\b(monday|tuesday|wednesday|thursday|friday|saturday|sunday)\b`)
	isoRe    = regexp.MustCompile(lead + `\b(\d{4}-\d{2}-\d{2})\b`)
	months   = `(jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*`
	dmRe     = regexp.MustCompile(lead + `\b(\d{1,2})(?:st|nd|rd|th)?\s+` + months + `\b`)
	mdRe     = regexp.MustCompile(lead + `\b` + months + `\s+(\d{1,2})(?:st|nd|rd|th)?\b`)
	clockRe  = regexp.MustCompile(`(?i)(?:\b(?:at|by|from)\s+)?\b(\d{1,2}):(\d{2})\s*(am|pm)?\b`)
	hourRe   = regexp.MustCompile(`(?i)(?:\b(?:at|by|from)\s+)?\b(\d{1,2})()\s*(am|pm)\b`)
	atRe     = regexp.MustCompile(`(?i)\bat\s+(\d{1,2})()()\b`)
	lenRe    = regexp.MustCompile(`(?i)(?:\bfor\s+|\(\s*)?\b(\d{1,3})\s*(minutes|minute|mins|min|hours|hour|hrs|hr|h)\b\s*\)?`)
	urgentRe = regexp.MustCompile(`(?i)\b(urgent|asap|important)\b\s*:?|!!+`)
	meetRe   = regexp.MustCompile(`(?i)\b(meet|meeting|call with|lunch|dinner|breakfast|coffee|appointment|dentist|doctor|interview|standup|class|lesson|workshop|visit|flight|party)\b`)
	gapRe    = regexp.MustCompile(`\s{2,}`)
)

// Pieces splits captured text into separate thoughts.
func Pieces(s string) []string {
	out := []string{}
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		l = strings.TrimSpace(bulletRe.ReplaceAllString(l, ""))
		if l == "" {
			continue
		}
		if noteRe.MatchString(l) {
			out = append(out, l)
			continue
		}
		for _, p := range strings.Split(strings.ReplaceAll(l, ". ", ";"), ";") {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

// Parse reads kind, date, time, length and urgency from one line.
func Parse(line string, now time.Time) Item {
	it := Item{Kind: "task", Priority: "normal"}
	s := strings.TrimSpace(line)
	if noteRe.MatchString(s) {
		return Item{Kind: "note", Title: noteRe.ReplaceAllString(s, ""), Priority: "normal"}
	}
	if remindRe.MatchString(s) {
		it.Kind, s = "reminder", remindRe.ReplaceAllString(s, "")
	} else {
		s = todoRe.ReplaceAllString(s, "")
	}
	take := func(re *regexp.Regexp) []string {
		m := re.FindStringSubmatch(s)
		if m != nil {
			s = strings.Replace(s, m[0], " ", 1)
		}
		return m
	}
	if m := take(urgentRe); m != nil {
		it.Priority = "high"
	}
	if m := take(isoRe); m != nil {
		if _, err := time.Parse("2006-01-02", m[1]); err == nil {
			it.Day = m[1]
		}
	} else if m := take(relRe); m != nil {
		d := now
		if strings.EqualFold(m[1], "tomorrow") {
			d = now.AddDate(0, 0, 1)
		}
		it.Day = d.Format("2006-01-02")
	} else if m := take(weekRe); m != nil {
		for i := 1; i <= 7; i++ {
			if d := now.AddDate(0, 0, i); strings.EqualFold(d.Weekday().String(), m[1]) {
				it.Day = d.Format("2006-01-02")
			}
		}
	} else if m := take(dmRe); m != nil {
		it.Day = monthDay(m[1], m[2], now)
	} else if m := take(mdRe); m != nil {
		it.Day = monthDay(m[2], m[1], now)
	}
	if m := take(lenRe); m != nil {
		it.Minutes, _ = strconv.ParseInt(m[1], 10, 64)
		if strings.HasPrefix(strings.ToLower(m[2]), "h") {
			it.Minutes *= 60
		}
		it.Minutes = min(it.Minutes, 720)
	}
	for _, re := range []*regexp.Regexp{clockRe, hourRe, atRe} {
		m := re.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		h, _ := strconv.Atoi(m[1])
		mi, _ := strconv.Atoi(m[2])
		ap := strings.ToLower(m[3])
		if ap == "pm" && h < 12 {
			h += 12
		} else if ap == "am" && h == 12 {
			h = 0
		} else if ap == "" && m[2] == "" && h > 0 && h < 7 {
			h += 12 // "at 3" means the afternoon
		}
		if h < 24 && mi < 60 {
			it.At, s = fmt.Sprintf("%02d:%02d", h, mi), strings.Replace(s, m[0], " ", 1)
		}
		break
	}
	if it.At != "" && it.Day == "" {
		d := now
		if it.At <= now.Format("15:04") {
			d = now.AddDate(0, 0, 1)
		}
		it.Day = d.Format("2006-01-02")
	}
	if it.Kind == "task" && it.At != "" {
		it.Kind = "reminder"
		if it.Minutes > 0 || meetRe.MatchString(s) {
			it.Kind = "event"
		}
	}
	if it.Kind == "task" && it.Day == "" && it.Minutes == 0 && len(line) > 160 {
		it.Kind = "note"
	}
	s = strings.Trim(gapRe.ReplaceAllString(s, " "), " ,.-:")
	if s == "" {
		s = strings.TrimSpace(line)
	}
	r := []rune(s)
	it.Title = strings.ToUpper(string(r[:1])) + string(r[1:])
	return it.clean(now)
}

func monthDay(d, m string, now time.Time) string {
	t, err := time.Parse("2 Jan 2006", fmt.Sprintf("%s %s %d", d, strings.ToUpper(m[:1])+strings.ToLower(m[1:3]), now.Year()))
	if err != nil {
		return ""
	}
	if t.Format("2006-01-02") < now.Format("2006-01-02") {
		t = t.AddDate(1, 0, 0)
	}
	return t.Format("2006-01-02")
}

// clean replaces unusable values, whether they come from a rule, a form or a model.
func (it Item) clean(now time.Time) Item {
	if !slices.Contains(kinds, it.Kind) {
		it.Kind = "task"
	}
	if it.Priority != "high" && it.Priority != "low" {
		it.Priority = "normal"
	}
	if _, err := time.Parse("2006-01-02", it.Day); err != nil {
		it.Day = ""
	}
	if _, err := time.Parse("15:04", it.At); err != nil {
		it.At = ""
	}
	if it.Minutes < 0 || it.Minutes > 720 {
		it.Minutes = 0
	}
	if it.Kind == "event" || it.Kind == "reminder" {
		if it.At == "" {
			it.At = "09:00"
		}
		if it.Day == "" {
			it.Day = now.Format("2006-01-02")
			if it.At <= now.Format("15:04") {
				it.Day = now.AddDate(0, 0, 1).Format("2006-01-02")
			}
		}
	}
	if it.Kind != "note" && it.Kind != "reminder" && it.Minutes == 0 {
		it.Minutes = 30
	}
	it.Title = strings.TrimSpace(it.Title)
	return it
}

// Block is a part of the day in minutes after midnight.
type Block struct {
	Start, End, Task int64
	Title            string
}

// Job is a task waiting for a place in the day.
type Job struct {
	ID, Minutes int64
	Title, Due  string
	Priority    string
	Deep        bool
	score       int
}

// Arrange fills the free time between busy blocks. It returns the placed
// blocks and the jobs that did not fit.
func Arrange(day string, from, to, pause int64, peak string, busy []Block, jobs []Job) ([]Block, []Job) {
	busy, jobs = slices.Clone(busy), slices.Clone(jobs)
	slices.SortFunc(busy, func(a, b Block) int { return int(a.Start - b.Start) })
	d, _ := time.Parse("2006-01-02", day)
	soon := d.AddDate(0, 0, 3).Format("2006-01-02")
	for i := range jobs {
		j := &jobs[i]
		switch {
		case j.Due == "":
		case j.Due < day:
			j.score += 100
		case j.Due == day:
			j.score += 80
		case j.Due <= soon:
			j.score += 40
		}
		switch j.Priority {
		case "high":
			j.score += 50
		case "low":
			j.score -= 20
		}
		if j.Minutes <= 0 {
			j.Minutes = 30
		}
	}
	out, cur := []Block{}, (from+4)/5*5
	fill := func(end int64) {
		for {
			best, top := -1, 0
			for i, j := range jobs {
				if cur+j.Minutes > end {
					continue
				}
				v := j.score
				if j.Deep == ((cur < 720) == (peak == "morning")) {
					v += 15
				}
				if best < 0 || v > top {
					best, top = i, v
				}
			}
			if best < 0 {
				return
			}
			j := jobs[best]
			out = append(out, Block{cur, cur + j.Minutes, j.ID, j.Title})
			cur += j.Minutes + pause
			jobs = slices.Delete(jobs, best, best+1)
		}
	}
	for _, b := range busy {
		fill(min(b.Start, to))
		cur = max(cur, b.End)
	}
	fill(to)
	return out, jobs
}

func minutes(hm string) int64 {
	t, err := time.Parse("15:04", hm)
	if err != nil {
		return 0
	}
	return int64(t.Hour()*60 + t.Minute())
}

func clock(m int64) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

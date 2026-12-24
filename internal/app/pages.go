package app

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/imranbru99/saner-ai-alternative-source-code/internal/platform"
)

func (s *service) routes() {
	a := s.a
	own := func(table string, c *ctx) (Row, error) {
		r, err := a.Record(table, c.WSID(), c.ID("id"))
		if err == nil && r.I("user_id") != c.UID() {
			return nil, platform.ErrNotFound
		}
		return r, err
	}
	a.Member("GET /app/capture", "editor", func(c *ctx) error {
		rs, err := a.DB.All("SELECT c.*,(SELECT COUNT(*) FROM capture_items WHERE capture_id=c.id) AS n,(SELECT COUNT(*) FROM capture_items WHERE capture_id=c.id AND state='open') AS waiting FROM captures c WHERE workspace_id=? AND user_id=? ORDER BY id DESC LIMIT 20", c.WSID(), c.UID())
		if err != nil {
			return err
		}
		return c.Render("capture", Row{"Title": "Capture", "Rows": rs})
	})
	a.Member("POST /app/capture", "editor", func(c *ctx) error {
		id, _, err := s.capture(c, c.F("text"))
		if err != nil {
			return err
		}
		return c.Go(fmt.Sprintf("/app/capture/%d", id), "")
	})
	a.Member("GET /app/capture/{id}", "editor", func(c *ctx) error {
		r, err := own("captures", c)
		if err != nil {
			return err
		}
		its, err := a.DB.All("SELECT * FROM capture_items WHERE capture_id=? ORDER BY id", r.I("id"))
		if err != nil {
			return err
		}
		n := 0
		for _, i := range its {
			if i.S("state") == "open" {
				n++
			}
		}
		return c.Render("sorted", Row{"Title": "Check and save", "R": r, "Items": its, "Waiting": n, "Kinds": kinds, "Levels": []string{"low", "normal", "high"}})
	})
	a.Member("POST /app/capture/{id}", "editor", func(c *ctx) error {
		r, err := own("captures", c)
		if err != nil {
			return err
		}
		its, err := a.DB.All("SELECT * FROM capture_items WHERE capture_id=? AND state='open' ORDER BY id", r.I("id"))
		if err != nil {
			return err
		}
		notes := int64(0)
		for _, i := range its {
			if c.F("keep_"+i.S("id")) != "" && c.F("kind_"+i.S("id")) == "note" {
				notes++
			}
		}
		if err := s.noteRoom(c, notes); err != nil {
			return err
		}
		kept := 0
		for _, i := range its {
			k, state := i.S("id"), "dropped"
			if c.F("keep_"+k) != "" {
				m, _ := strconv.ParseInt(c.F("minutes_"+k), 10, 64)
				if _, _, err := s.keep(c.WSID(), c.User, Item{c.F("kind_" + k), c.F("title_" + k), c.F("day_" + k), c.F("at_" + k), m, c.F("priority_" + k)}); err != nil {
					return err
				}
				state = "kept"
				kept++
			}
			if _, err := a.DB.Run("UPDATE capture_items SET state=? WHERE id=?", state, i.I("id")); err != nil {
				return err
			}
		}
		day, _ := s.day(c.User, "")
		if _, err := s.plan(c.WSID(), c.User, day); err != nil {
			return err
		}
		return c.Go("/app", fmt.Sprintf("Saved %d of %d items and updated the plan.", kept, len(its)))
	})
	a.Member("POST /app/plan", "editor", func(c *ctx) error {
		day, _ := s.day(c.User, c.F("day"))
		left, err := s.plan(c.WSID(), c.User, day)
		if err != nil {
			return err
		}
		msg := "The plan is ready. Everything fits."
		if len(left) > 0 {
			msg = fmt.Sprintf("The plan is ready. %d tasks do not fit in this day.", len(left))
			if len(left) == 1 {
				msg = "The plan is ready. 1 task does not fit in this day."
			}
		}
		return c.Go("/app?day="+day, msg)
	})
	a.Member("GET /app/focus/{id}", "viewer", func(c *ctx) error {
		t, err := a.Record("tasks", c.WSID(), c.ID("id"))
		if err != nil {
			return err
		}
		return c.Render("focus", Row{"Title": t.S("title"), "T": t, "Spent": a.DB.Int("SELECT COALESCE(SUM(minutes),0) FROM focus_sessions WHERE task_id=? AND user_id=?", t.I("id"), c.UID())})
	})
	a.Member("POST /app/focus/{id}", "editor", func(c *ctx) error {
		t, err := a.Record("tasks", c.WSID(), c.ID("id"))
		if err != nil {
			return err
		}
		if m, _ := strconv.ParseInt(c.F("minutes"), 10, 64); m > 0 {
			if _, err := a.DB.Insert("focus_sessions", Row{"workspace_id": c.WSID(), "user_id": c.UID(), "task_id": t.I("id"), "minutes": min(m, 720), "day": s.now(c.User).Format("2006-01-02"), "created_at": platform.Now()}); err != nil {
				return err
			}
		}
		if c.F("done") != "" {
			if err := s.finish(c.User, t); err != nil {
				return err
			}
			return c.Go("/app", "Done: "+platform.Trunc(80, t.S("title")))
		}
		return c.Go(fmt.Sprintf("/app/focus/%d", t.I("id")), "Session saved.")
	})
	a.Member("GET /app/ask", "editor", func(c *ctx) error {
		rs, err := a.DB.All("SELECT * FROM questions WHERE workspace_id=? AND user_id=? ORDER BY id DESC LIMIT 12", c.WSID(), c.UID())
		if err != nil {
			return err
		}
		for _, r := range rs {
			ps := []passage{}
			_ = json.Unmarshal([]byte(r.S("sources")), &ps)
			r["Sources"] = ps
		}
		return c.Render("ask", Row{"Title": "Ask your notes", "Rows": rs, "Notes": a.DB.Int("SELECT COUNT(*) FROM notes WHERE workspace_id=?", c.WSID())})
	})
	a.Member("POST /app/ask", "editor", func(c *ctx) error {
		if _, err := s.ask(c, c.F("q")); err != nil {
			return err
		}
		return c.Go("/app/ask", "")
	})
	a.Member("GET /app/week", "viewer", func(c *ctx) error {
		now, ds := s.now(c.User), []Row{}
		most, done, focus := int64(1), int64(0), int64(0)
		for i := 6; i >= 0; i-- {
			d := now.AddDate(0, 0, -i)
			k := d.Format("2006-01-02")
			ts, err := a.DB.All("SELECT id,title FROM tasks WHERE workspace_id=? AND owner_id=? AND done_day=? ORDER BY id", c.WSID(), c.UID(), k)
			if err != nil {
				return err
			}
			m := a.DB.Int("SELECT COALESCE(SUM(minutes),0) FROM focus_sessions WHERE workspace_id=? AND user_id=? AND day=?", c.WSID(), c.UID(), k)
			most, done, focus = max(most, m), done+int64(len(ts)), focus+m
			ds = append(ds, Row{"label": d.Format("Mon 2 Jan"), "tasks": ts, "minutes": m})
		}
		late, err := a.DB.All("SELECT * FROM tasks WHERE workspace_id=? AND owner_id=? AND status='open' AND due<>'' AND due<? ORDER BY due", c.WSID(), c.UID(), now.Format("2006-01-02"))
		if err != nil {
			return err
		}
		return c.Render("week", Row{"Title": "Last seven days", "Days": ds, "Most": most, "Done": done, "Focus": focus, "Late": late})
	})
	a.Member("GET /app/planner", "viewer", func(c *ctx) error {
		return c.Render("planner", Row{"Title": "Planner", "P": s.planner(c.UID()), "Zone": s.zone(c.User).String(), "Base": a.Cfg.BaseURL})
	})
	a.Member("POST /app/planner", "viewer", func(c *ctx) error {
		if c.F("feed") != "" {
			_, err := a.DB.Run("UPDATE planners SET feed=? WHERE user_id=?", platform.Token(20), c.UID())
			if err != nil {
				return err
			}
			return c.Go("/app/planner", "The old calendar address no longer works.")
		}
		z, st, en, peak := c.F("timezone"), c.F("starts"), c.F("ends"), c.F("peak")
		if _, err := time.LoadLocation(z); err != nil || z == "" || z == "Local" {
			return platform.UserError("Enter a time zone such as Asia/Dhaka.")
		}
		if okTime(st) != nil || okTime(en) != nil || st >= en {
			return platform.UserError("The day must end after it starts. Use times such as 09:00.")
		}
		pause, err := strconv.Atoi(c.F("pause"))
		if err != nil || pause < 0 || pause > 60 {
			return platform.UserError("The pause must be between 0 and 60 minutes.")
		}
		if peak != "afternoon" {
			peak = "morning"
		}
		s.planner(c.UID())
		if _, err := a.DB.Run("UPDATE planners SET starts=?,ends=?,pause=?,peak=? WHERE user_id=?", clock(minutes(st)), clock(minutes(en)), pause, peak, c.UID()); err != nil {
			return err
		}
		if _, err := a.DB.Run("UPDATE users SET timezone=? WHERE id=?", z, c.UID()); err != nil {
			return err
		}
		l, _ := time.LoadLocation(z)
		rs, _ := a.DB.All("SELECT id,day,at FROM reminders WHERE created_by=? AND status='waiting'", c.UID())
		for _, r := range rs {
			_, _ = a.DB.Run("UPDATE reminders SET fire_at=? WHERE id=?", fireAt(r.S("day"), r.S("at"), l), r.I("id"))
		}
		return c.Go("/app/planner", "Planner saved.")
	})
	a.Public("GET /calendar/{token}", s.feed)
	a.API("POST /api/v1/capture", "editor", func(c *ctx) error {
		var b struct {
			Text string `json:"text"`
			Save bool   `json:"save"`
		}
		if json.NewDecoder(c.R.Body).Decode(&b) != nil {
			return platform.UserError("Send a JSON object with text.")
		}
		id, items, err := s.capture(c, b.Text)
		if err != nil {
			return err
		}
		if b.Save {
			n := int64(0)
			for _, it := range items {
				if it.Kind == "note" {
					n++
				}
			}
			if err := s.noteRoom(c, n); err != nil {
				return err
			}
			for _, it := range items {
				if _, _, err := s.keep(c.WSID(), c.User, it); err != nil {
					return err
				}
			}
			if _, err := a.DB.Run("UPDATE capture_items SET state='kept' WHERE capture_id=?", id); err != nil {
				return err
			}
		}
		return c.JSON(201, Row{"id": id, "items": items, "saved": b.Save})
	})
	a.API("GET /api/v1/plan", "viewer", func(c *ctx) error {
		day, _ := s.day(c.User, c.F("day"))
		out := []Row{}
		for _, b := range s.blocks(c.WSID(), c.UID(), day) {
			out = append(out, Row{"type": "task", "id": b.I("task_id"), "title": b.S("title"), "from": clock(b.I("start")), "to": clock(b.I("stop")), "status": b.S("status")})
		}
		for _, e := range s.events(c.WSID(), c.UID(), day) {
			out = append(out, Row{"type": "event", "id": e.I("id"), "title": e.S("title"), "from": e.S("starts"), "to": clock(min(minutes(e.S("starts"))+e.I("minutes"), 1440))})
		}
		return c.JSON(200, Row{"day": day, "blocks": out})
	})
	a.API("POST /api/v1/plan", "editor", func(c *ctx) error {
		day, _ := s.day(c.User, c.F("day"))
		left, err := s.plan(c.WSID(), c.User, day)
		if err != nil {
			return err
		}
		names := []string{}
		for _, j := range left {
			names = append(names, j.Title)
		}
		return c.JSON(200, Row{"day": day, "does_not_fit": names})
	})
	a.API("POST /api/v1/ask", "editor", func(c *ctx) error {
		var b struct {
			Question string `json:"question"`
		}
		if json.NewDecoder(c.R.Body).Decode(&b) != nil {
			return platform.UserError("Send a JSON object with a question.")
		}
		r, err := s.ask(c, b.Question)
		if err != nil {
			return err
		}
		return c.JSON(200, Row{"answer": r["answer"], "engine": r["engine"], "sources": json.RawMessage(r.S("sources"))})
	})
}

var icsEsc = strings.NewReplacer("\\", "\\\\", ";", "\\;", ",", "\\,", "\r", "", "\n", "\\n")

// fold splits a calendar line after 75 bytes without cutting a character.
func fold(l string) string {
	var b strings.Builder
	n := 0
	for _, r := range l {
		if n+utf8.RuneLen(r) > 74 {
			b.WriteString("\r\n ")
			n = 1
		}
		b.WriteRune(r)
		n += utf8.RuneLen(r)
	}
	return b.String() + "\r\n"
}

func (s *service) feed(c *ctx) error {
	tok, ok := strings.CutSuffix(c.R.PathValue("token"), ".ics")
	p, _ := s.a.DB.One("SELECT u.* FROM planners p JOIN users u ON u.id=p.user_id WHERE p.feed=? AND u.status='active'", tok)
	if !ok || p == nil {
		return platform.ErrNotFound
	}
	l, uid := s.zone(p), p.I("id")
	since := time.Now().In(l).AddDate(0, 0, -30).Format("2006-01-02")
	ev, err := s.a.DB.All("SELECT e.* FROM events e JOIN members m ON m.workspace_id=e.workspace_id AND m.user_id=? WHERE e.day>=? AND (e.created_by=? OR e.everyone=1) ORDER BY day LIMIT 1000", uid, since, uid)
	if err != nil {
		return err
	}
	bl, err := s.a.DB.All("SELECT b.*,t.title FROM plan_blocks b JOIN tasks t ON t.id=b.task_id JOIN members m ON m.workspace_id=b.workspace_id AND m.user_id=b.user_id WHERE b.user_id=? AND b.day>=? ORDER BY day LIMIT 1000", uid, since)
	if err != nil {
		return err
	}
	var b strings.Builder
	line := func(v string) { b.WriteString(fold(v)) }
	stamp := func(n int64) string { return time.Unix(n, 0).UTC().Format("20060102T150405Z") }
	entry := func(id string, start, end, made int64, title, place string) {
		line("BEGIN:VEVENT")
		line("UID:" + id + "@quietdesk")
		line("DTSTAMP:" + stamp(made))
		line("DTSTART:" + stamp(start))
		line("DTEND:" + stamp(end))
		line("SUMMARY:" + icsEsc.Replace(title))
		if place != "" {
			line("LOCATION:" + icsEsc.Replace(place))
		}
		line("END:VEVENT")
	}
	line("BEGIN:VCALENDAR")
	line("VERSION:2.0")
	line("PRODID:-//Quietdesk//Plan//EN")
	line("X-WR-CALNAME:Quietdesk")
	for _, e := range ev {
		st := fireAt(e.S("day"), e.S("starts"), l)
		entry("event-"+e.S("id"), st, st+e.I("minutes")*60, e.I("created_at"), e.S("title"), e.S("place"))
	}
	for _, x := range bl {
		st := fireAt(x.S("day"), clock(x.I("start")), l)
		entry("block-"+x.S("id"), st, st+(x.I("stop")-x.I("start"))*60, st, x.S("title"), "")
	}
	line("END:VCALENDAR")
	c.W.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	c.W.Header().Set("Cache-Control", "private, max-age=300")
	_, err = c.W.Write([]byte(b.String()))
	return err
}

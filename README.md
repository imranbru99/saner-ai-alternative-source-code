<p align="center"><img src="web/static/icon.svg" width="72" alt="Quietdesk logo"></p>
<h1 align="center">Quietdesk: Saner.AI alternative in Go</h1>
<p align="center">A self-hosted personal assistant for busy minds: one capture box, a day plan that fits, notes, reminders and focus sessions.<br>Full source code: public site, user panel, team roles, billing, support desk and admin.</p>

![A planned day with tasks placed around two events](docs/screenshots/day.jpg)

## What it does

Write down everything in one box. Quietdesk sorts it, plans the day around your appointments and shows one task at a time.

- **Capture**: free text becomes tasks, events, reminders and notes, with dates, times, lengths and urgency recognised; you check the list before it is saved
- **Day plan**: tasks are placed around events by deadline, priority, length and your best hours for deep work, with pauses
- **An honest plan**: tasks that do not fit are listed instead of squeezed in
- **Focus mode** with one task and a timer; sessions are counted in your week
- **Repeating tasks**: daily, weekly or monthly
- **Reminders** in the app and by email, in your own time zone
- **Notes** in Markdown with folders, tags, pins and related notes
- **Ask your notes**: answers with a link to each source
- **Calendar feed**: a private address that calendar apps can subscribe to
- **Week review**: tasks done, minutes in focus and what is overdue

Tasks, events and notes are shared in a workspace. Day plans, captures, questions and focus sessions are private to each person. Quietdesk does not read your mailbox or write to other calendars.

## Screenshots

| Sorting captured text | Focus mode |
| --- | --- |
| ![Checking sorted items](docs/screenshots/sorted.jpg) | ![Focus timer](docs/screenshots/focus.jpg) |

| Ask your notes | Notes |
| --- | --- |
| ![Answer with sources](docs/screenshots/ask.jpg) | ![Note with related notes](docs/screenshots/note.jpg) |

| Week | Planner |
| --- | --- |
| ![Last seven days](docs/screenshots/week.jpg) | ![Working hours and calendar address](docs/screenshots/planner.jpg) |

| Public site | Mobile |
| --- | --- |
| ![Home page](docs/screenshots/home.jpg) | <img src="docs/screenshots/mobile.jpg" width="260" alt="Day plan on a phone"> |

## API example

```bash
curl -X POST http://127.0.0.1:8080/api/v1/capture \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"text": "Lunch with Mila on friday at 12:30", "save": true}'

curl http://127.0.0.1:8080/api/v1/plan -H "Authorization: Bearer $API_KEY"

curl -X POST http://127.0.0.1:8080/api/v1/ask \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"question": "What do I bring to the workshop?"}'
```

## Business features in every workspace

| Area | What is included |
| --- | --- |
| Public site | Home, features, pricing, about, FAQ, blog, contact, status, API docs, terms, privacy, sitemap |
| Accounts | Sign-up, sign-in, password reset, device list, rate limits |
| Teams | Several workspaces per user, email invitations, seat limits |
| Billing | Plans with enforced limits, invoices, manual payment approval, Stripe Checkout with signed webhooks |
| Support | Ticket threads between customers and staff |
| API | REST API, scoped keys (read-only or read and write), 120 requests a minute per key |
| Data | Search, filters and CSV export in every module |
| Administration | Users, workspaces, invoices, support desk, messages, blog, email log, audit log, settings |
| Live updates | Notifications over server-sent events |

## Roles

| Role | Access |
| --- | --- |
| Owner | Everything in the workspace, including plan and payments |
| Manager | Team, API keys, model connection, activity log, all modules |
| Editor | Create and change records, start work |
| Viewer | Read and export |
| Support (platform) | Users and workspaces (read), tickets, contact messages |
| Administrator (platform) | The whole installation |

## Quick start

You need Go 1.27 or newer, or Docker.

```bash
git clone https://github.com/imranbru99/saner-ai-alternative-source-code.git
cd saner-ai-alternative-source-code
go run . -demo
```

Open http://127.0.0.1:8080 and sign in with `owner@demo.test` and `demo-pass-2026`. The same password works for `admin@`, `support@`, `manager@`, `editor@` and `viewer@demo.test`. The `-demo` flag is for local testing only.

### Production

```bash
cp .env.example .env
# set BASE_URL, ADMIN_EMAIL and ADMIN_PASSWORD in .env
docker compose up -d --build
```

Put a reverse proxy with HTTPS in front of port 8080 and set `TRUST_PROXY=true` in `.env`, so that limits count each visitor and not the proxy. The proxy has to add the visitor's address to `X-Forwarded-For`, and port 8080 should be reachable only through it. Back up the `data` volume: it holds the database and the encryption key.

## Connecting a language model

Without a model, capture sorting, planning, reminders and note search follow built-in rules. The rules understand English dates and times. Connect any endpoint that follows the OpenAI chat completions format (OpenAI, OpenRouter, Groq, vLLM, Ollama and others) to sort free text in other languages and to get written answers from your notes. If the model fails, the rules take over.

Set it for the whole server with `LLM_BASE_URL`, `LLM_API_KEY` and `LLM_MODEL`, or per workspace under **Settings**. Keys are stored encrypted with AES-GCM.

To let workspaces use a model on a private address, set `ALLOW_PRIVATE_NETWORK=true`. It is off by default so that users cannot reach your internal network.

## Technology

- Go with the standard library HTTP server, router and templates
- SQLite in WAL mode through a pure Go driver, so there is no CGO and no separate database
- Server-rendered pages with a small amount of plain JavaScript, no front-end build step
- One binary with every template and asset embedded
- PBKDF2 password hashing, cross-origin request protection, content security policy, private-address blocking for outgoing requests

```
main.go              start-up and shutdown
internal/platform    accounts, roles, billing, support, administration, module engine
internal/agent       model client and network safety
internal/app         product modules
web                  templates, styles, scripts
```

Run the checks with `go vet ./... && go test ./...`.

## Known limits

- One server process per database. SQLite suits small and medium teams, not multi-server clusters.
- Paid plans last one month and are renewed by a new payment. There is no automatic card renewal.
- The Docker files are provided as a starting point and were not run in the release checks.
- Stripe and email need your own accounts and keys. Test them with your credentials before launch.
- The terms and privacy pages are templates and need legal review.

## License

[MIT](LICENSE)

## Notice

Quietdesk is an independent project with its own code and design. It is not affiliated with, endorsed by or derived from Saner.AI or the company behind it. That name is used only to describe the kind of software this is an alternative to.

## Contact

Built and maintained by **Imran Ahmed**. For custom development, installation, integrations or a tailored version of this project:

- Contact: https://imrandev.bd/contact
- Website: https://imrandev.bd
- GitHub: https://github.com/imranbru99

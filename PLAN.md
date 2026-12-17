# MagicStream enhancement plan

Goal: a portfolio project for Go developer roles, with a watch party, audience reviews, TMDB import and a redesigned UI.

## Current status (2026-12-17)

Phases 0 to 3 are built and committed. **Next: check phase 3 by hand, then phase 4.** Nothing has been pushed.

How the code is laid out:

- Server: `main.go`, `cmd/seed`, `internal/{config,models,auth,repository,service,worker,handler,middleware,ai,tmdb,seed}`
- Client: design tokens in `src/tokens.css`, rules in `design.md` at the repo root, shared pieces in `src/components/ui`
- Public: `GET /movies` and `GET /movie/:imdb_id`. Admin routes require the `ADMIN` role.

To run: `go run .` (server), `npm run dev` (client), `go run ./cmd/seed` (demo data).

Good to know:

- Reviews: rules in `internal/service/reviews.go`, workers in `internal/worker`, transactions in `internal/repository/reviews.go`.
- Ranking value `999` means unranked. Recommendations sort ascending, so 1 is best.
- Transactions need a replica set.

Still to check for phase 3:

- The transaction test has not run; it needs `MONGODB_TEST_URI` pointing at a throwaway replica set.
- No review has been analysed by the real OpenAI API yet.

Small leftovers:

- `go test -race` has not run (no C compiler on this machine).
- Highlander 2 has ranking name `bad` instead of `Bad` (value 4 is correct).

## Order of work

| Phase | What | Why here |
|---|---|---|
| 0 | Foundation and fixes | Everything else builds on it |
| 1 | TMDB import and movie CRUD | Gives real movies and posters to design with |
| 2 | UI redesign | Done before the new pages, so they're built only once |
| 3 | Audience reviews | Background workers |
| 4 | Watch party | WebSockets and mutex |
| 5 | Ship | Docker, CI, deployment, README |

## Phase 0: foundation and fixes

- [ ] `git init` and `.gitignore` done; still to check: no `.env` was ever published (rotate keys if it was)
- [x] Fix ranking: a reply that matches no ranking name is an error, not `rankVal = 0`
- [x] Load config once at startup; remove `godotenv.Load` elsewhere
- [x] Use the request context, with shorter timeouts
- [x] Split into handler, service and repository layers
- [x] Unique indexes on `users.email` and `movies.imdb_id`
- [x] Stop returning internal error text to clients
- [x] Cross-site requests rejected (the CORS check already did this; now tested), rate limit on login
- [x] Graceful shutdown, `slog` logging, `go mod tidy`
- [x] Tests for auth and ranking

Done when: the app behaves as before and `go test ./...` passes.

## Phase 1: TMDB import and movie CRUD

Status: done.

| Endpoint (admin) | Purpose |
|---|---|
| `GET /admin/tmdb/search?q=` | Search TMDB |
| `POST /admin/tmdb/import` | Import selected IDs |
| `PATCH /movie/:imdb_id` | Edit a movie |
| `DELETE /movie/:imdb_id` | Delete a movie |

- Import concurrently with `errgroup` and `SetLimit(5)`; one failure doesn't stop the rest.
- Return a result per movie: imported, skipped (already exists) or failed (for example, no trailer).
- Match TMDB genres to your genres by name, because the IDs differ. Missing genres are added.
- Imported movies start as unranked.
- Add pagination and search to `GET /movies`.
- Keep the TMDB key on the server and show TMDB attribution in the footer.

Done when: an admin can import, edit and delete movies from the app.

Seeding (`go run ./cmd/seed`), so later phases have content:

- [x] Import a set list of movies using the importer
- [x] Create a demo user (with favourite genres) and a demo admin
- [x] Safe to run twice without duplicates

## Phase 2: UI redesign (Hallmark)

1. Answer three questions: who it's for, the main action, and the tone.
2. Hallmark scans the client and proposes a theme and page layouts. Approve them before any code.
3. Approve the list of files to change or delete, including whether Bootstrap goes.
4. Build design tokens, header and footer.
5. Redesign Home, Recommended, Login, Register and the admin review page.
6. Add new pages: movie detail with trailer player, and admin import.
7. Check at 320, 375, 414 and 768 px wide, plus loading, empty and error states.

Status: done. Movie page, banner and Bootstrap removal included.

Existing routes stay. Watch room and review screens use the same design when built.

Done when: no page still has the old styling.

## Phase 3: audience reviews

Status: built; see the checks listed under current status.

Data: a `reviews` collection with movie, user, text, status (`pending`, `processing`, `done`, `failed`), ranking, attempts and timestamps. One review per user per movie.

| Endpoint | Purpose |
|---|---|
| `GET /movie/:imdb_id/reviews` | List reviews |
| `POST /movie/:imdb_id/reviews` | Create (returns `202`) |
| `PATCH /reviews/:id` | Edit own, analysed again |
| `DELETE /reviews/:id` | Delete own (admin can delete any) |

- A fixed number of worker goroutines, stopped by context on shutdown.
- Workers claim a review with `FindOneAndUpdate`, so two never take the same one. No mutex is needed here.
- Retry with backoff, then mark `failed`.
- A review stuck in `processing` after a crash goes back to `pending`.
- Update the review and the movie's average in one transaction, so nothing is counted twice.
- Edits and deletes adjust the average. An edited review ignores the result of an older analysis.
- The admin review stays as an editor's note. Its ranking is shown until the first audience review is analysed, and again if all audience reviews are removed.
- Reviews are at most 1,000 characters, and posting and editing are rate limited, to cap OpenAI cost.
- Others see only the reviewer's first name.

Done when: posting a review returns immediately, and pending reviews survive a restart.

Seeding:

- [x] Add labelled sample reviews with rankings already set, so no OpenAI calls are needed
- [x] Write them from 3 sample accounts, so the demo user can still post on any movie

## Phase 4: watch party

| Endpoint | Purpose |
|---|---|
| `POST /rooms` | Create a room for a movie |
| `GET /rooms/:id/ws` | Join over WebSocket |

- The host controls play, pause and seek; everyone can chat.
- Hub: map of rooms guarded by a mutex. Each room has its own `sync.RWMutex` over viewers and playback state.
- One reader and one writer goroutine per connection. Never send on the network while holding a lock.
- A slow viewer is disconnected, so the room isn't blocked and they rejoin with fresh state.
- The server stores position and update time, so late joiners start at the right point.
- Ping to detect dropped connections; delete empty rooms.
- Check the login cookie and the `Origin` header on connect.
- The client uses the YouTube IFrame Player API.
- Tests: many viewers joining, leaving and sending at once, run with `go test -race`.

Limit: rooms live in memory, so this works on one server. Say so in the README; Redis pub/sub is the later step.

Done when: two browsers stay in sync and the race test passes.

## Phase 5: ship

- [ ] Docker Compose for API, client and MongoDB (as a replica set, which transactions require)
- [ ] GitHub Actions: lint, test with `-race`, build
- [ ] Deploy
- [ ] Set the trusted proxy so the login rate limit sees real client IPs
- [ ] README with screenshots, architecture diagram and design decisions
- [ ] Measure review response time and watch-party capacity, and report only measured numbers

Demo access for reviewers:

- [ ] "Demo user" and "Demo admin" buttons on the login page
- [ ] `docker compose up` runs the seed
- [ ] Rate limit AI calls and reset demo data on a schedule, since anyone can use the demo admin
- [ ] README explains what to try, including opening a watch room in two tabs

## Not included

Payments, hosting full movies (trailers only), recommendations by machine learning, more than one server.

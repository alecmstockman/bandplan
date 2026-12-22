# PostHog setup

The integration runs in the Go server. It adds no browser tracking, session
recordings, pageview collection, or database/data-warehouse connection.

## Deployment

Set these variables on the BandPlan Railway service before deploying this PR:

- `POSTHOG_PROJECT_TOKEN`: the project token from PostHog project 768095.
  Use a project token, not a personal API key. Do not commit it to Git.
- `POSTHOG_HOST`: optional; defaults to `https://us.i.posthog.com`.

Without a token, the app runs with analytics disabled. A local `.env` file
does not configure Railway. Use a separate PostHog project for development if
you want to keep test traffic out of production analytics.

## Data sent

- The 13 custom activity events are linked to the existing user UUID.
- Login identifies the user's email; registration identifies name and email.
  These person properties are personal data even though custom activity event
  properties do not contain them.
- `chat_message_sent` accepts only `band_id`, `chat_id`, `is_reply`, and a
  numeric mention count. Message bodies, previews, replies, and mentioned user
  identities are discarded even if accidentally supplied to the capture helper.
- Warnings and errors go to Error Tracking with the static application log
  message, error type when available, SDK stack trace, and request ID. Raw error
  strings and arbitrary log attributes are not exported. Full original error
  details stay in the server logs; use the request ID to correlate them.
- Authenticated handler panics retain user identity. Authentication failures,
  background work, and log calls without request context use `bandplan-server`.
- Only the explicitly added startup/login/registration log lines go to PostHog
  Logs. The full Railway log stream is not forwarded.

Keep error log messages static. Put variable details in attributes so they stay
in server logs rather than becoming a PostHog exception title/description.

## Validation

CI runs formatting, `go vet ./...`, `go test ./...`, and `go build ./...`.
The analytics integration test uses a local HTTP ingestion server and a fake
token to verify event delivery, OTLP log export, user identity, and exclusion of
chat content from events and exceptions. It does not send data to PostHog.

After deployment, log in, create a test item, and send a test chat message.
Confirm the corresponding events in PostHog project 768095 and inspect the
chat event properties to confirm only activity metadata is present. Confirm
the startup/login log records under service `bandplan`. The starter dashboard
is https://us.posthog.com/project/768095/dashboard/2541932.

Live ingestion and dashboard visibility must be verified separately with the
real project token; a passing local test does not prove project configuration.

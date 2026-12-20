# aws-sns-slack-forwarder-go

AWS Lambda function that forwards Amazon SNS messages to Slack channels, routed
by topic and subject.

## Features

- Route messages to channels by topic ARN, exact or regex, and subject regex
- Routes are checked in order and the first match wins
- Send unmatched messages to a default channel, or drop them
- Pretty-prints JSON messages, such as CloudWatch alarms
- Keep the Slack token and routes in SSM Parameter Store
- One function serves any number of topics

## How it works

SNS invokes the function with each message. The function picks the first
enabled route whose topic and subject match, or the default channel when none
does, and posts a Slack message with the topic name, subject, timestamp, body,
region, account and message ID.

Bodies that are JSON are indented; bodies over 2,500 characters are truncated.
The message color follows keywords in the subject: red for `error`, `critical`,
`fatal` or `fail`; orange for `warn`, `caution` or `alert`; green for
`success`, `complete` or `info`; blue otherwise.

## Usage

The [terraform-aws-sns-slack-forwarder](https://github.com/cruxstack/terraform-aws-sns-slack-forwarder)
module creates the topics, builds and deploys this function, and keeps the
token and routes in SSM Parameter Store:

```hcl
module "sns_slack_forwarder" {
  source = "github.com/cruxstack/terraform-aws-sns-slack-forwarder?ref=v0.x.x"

  name                  = "alerts"
  default_slack_channel = "C0123456789"

  topics = {
    alerts = {}
  }
}
```

You need a Slack bot token with the `chat:write` scope. Add
`chat:write.public` to post to public channels without inviting the bot.

To deploy it yourself, run `make package-lambda` to build `dist/function.zip`,
create a function with runtime `provided.al2023`, handler `bootstrap` and
architecture `x86_64`, set the variables below and subscribe it to your
topics. [cmd/lambda/README.md](cmd/lambda/README.md) walks through this with
the AWS CLI. The role needs `ssm:GetParameter` on any parameters you use; see
[examples/iam-policy.json](examples/iam-policy.json).

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `SLACK_TOKEN` | | Required. Slack bot token, or the ARN of an SSM parameter that holds it. |
| `SLACK_DEFAULT_CHANNEL` | | Channel ID for unmatched messages. Required when `FALLBACK_ENABLED` is `true`. |
| `SNS_ROUTES` | | Routes as a JSON array. |
| `SNS_ROUTES_PARAM_ARN` | | ARN of an SSM parameter that holds the routes JSON. Overrides `SNS_ROUTES`. |
| `FALLBACK_ENABLED` | `true` | Post unmatched messages to the default channel. When `false`, they are dropped. |
| `DEBUG_ENABLED` | `false` | Log how each route matched. |

SSM parameters are read with decryption, so `SecureString` works. The token
and routes are read once per Lambda container. With no routes, every message
goes to the default channel.

## Routes

```json
[
  {
    "name": "production-alerts",
    "sns_topic_arn": "arn:aws:sns:us-east-1:123456789012:prod-alerts",
    "slack_channel_id": "C01234567890",
    "enabled": true
  },
  {
    "name": "error-alerts",
    "sns_topic_arn_pattern": ".*-errors$",
    "message_subject_pattern": "ERROR|CRITICAL",
    "slack_channel_id": "C05555555555",
    "enabled": true
  }
]
```

| Field | Required | Description |
| --- | --- | --- |
| `name` | yes | Name shown in logs. |
| `sns_topic_arn` | one of these | Exact topic ARN to match. Wins if both are set. |
| `sns_topic_arn_pattern` | one of these | Regex matched against the topic ARN. |
| `message_subject_pattern` | no | Regex the subject must also match. |
| `slack_channel_id` | yes | Channel to post to. |
| `enabled` | yes | The route is skipped unless this is `true`. |

Patterns use Go regex syntax, match anywhere in the string and are case
sensitive; prefix `(?i)` to ignore case. See
[examples/routes.json](examples/routes.json) for more.

## Development

```sh
make test            # unit and integration tests
make test-unit       # unit tests only
make test-verify     # integration tests only
make build           # dist/bootstrap for Linux x86_64
make package-lambda  # dist/function.zip
```

The integration tests run the app against a mock Slack API on
`localhost:9003`, using the scenarios in
[fixtures/scenarios.json](fixtures/scenarios.json); they need no credentials.
Run one scenario with `go run ./cmd/verify -filter <name> -verbose`.

## License

Apache-2.0. See [LICENSE](LICENSE).

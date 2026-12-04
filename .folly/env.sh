# Test data for the acceptance tests that run against Folly. Source this file before `make testacc`:
#   . .folly/env.sh
# The tests read it from the environment, as they do for the real APIs. Folly does not check these values,
# so they are not real ports, URLs, or keys.

# TestAccFabricStreamSubscription_PFCR: the destinations of the stream subscriptions
export TF_ACC_FABRIC_STREAM_TEST_DATA='{"slack":{"uri":"https://hooks.slack.test/x"},"pagerDuty":{"host":"https://events.pagerduty.test","change_uri":"/c","alert_uri":"/a","integrationKey":"k"},"datadog":{"host":"https://api.datadog.test","applicationKey":"a","event_uri":"/e","metric_uri":"/m","APIKey":"k"},"msteams":{"uri":"https://teams.test/x"},"webhook":{"event_uri":"https://hook.test/e","metric_uri":"https://hook.test/m"}}'

# TestAccFabricCreateServiceProfile_PFCR: the ports of the profile
export TF_ACC_FABRIC_DEDICATED_PORTS='{"pfcr":{"dot1q":[{"uuid":"c791f8cb-5cc9-cc90-8ce0-306a5c00a4ee","type":"XF_PORT","location":{"metroCode":"SV"}}],"qinq":[{"uuid":"c791f8cb-5cc9-cc90-8ce0-306a5c00a4ef","type":"XF_PORT","location":{"metroCode":"SV"}}]}}'

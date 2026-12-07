# Acceptance tests against Folly

[Folly](https://github.com/equinix-labs/folly) is a mock of the Equinix APIs. It reads the API descriptions of the
[Equinix API catalog](https://docs.equinix.com/.well-known/api-catalog), validates every request and response against
them, and answers with scenarios that [Arazzo](https://spec.openapis.org/arazzo/latest.html) workflows describe.

Some acceptance tests of the provider run against Folly, and not against the real APIs. They need no Equinix account and
no secrets, they create nothing on real infrastructure, and they cost nothing. They run in the same way on your computer
and on GitHub: `make testacc`, with `EQUINIX_API_ENDPOINT` pointing at Folly.

## Run the tests locally

You need Go (the version in `go.mod`) and Node.js 22 or later. The test framework (`terraform-plugin-testing`) runs the
Terraform CLI, as in the other acceptance tests. It uses the `terraform` on your `PATH` (1.5 or later), and it downloads
one if there is none. Set `TF_ACC_TERRAFORM_PATH` to use a specific binary.

**1. Start Folly** (in a second terminal, and keep it running):

```sh
git clone https://github.com/equinix-labs/folly && cd folly   # once
npm ci && npm run build                                       # once, and after you update Folly
node dist/cli.js sync --out specs                             # downloads the API descriptions from docs.equinix.com
node dist/cli.js serve --out specs --config <path to this repository>/.folly/folly.yaml
```

Folly listens on `http://127.0.0.1:4010`. Restart it for a clean state before you run the tests again.

**2. Run the tests** (in the root of this repository):

```sh
export EQUINIX_API_ENDPOINT=http://127.0.0.1:4010
export EQUINIX_API_CLIENTID=folly          # Folly accepts any value, and it issues the token itself
export EQUINIX_API_CLIENTSECRET=folly
. .folly/env.sh                      # test data that some tests read from the environment (ports, URLs)

# all the tests that are listed in .folly/tests.txt
TESTS=$(grep -v '^#' .folly/tests.txt | paste -s -d '|' -)
make testacc TESTS_REGEXP="^(${TESTS})\$\$"

# one test
make testacc TESTS_REGEXP='^TestAccFabricRouteFilterPolicy_PFCR$$'
```

`TESTS_REGEXP` is the `-run` pattern of `make testacc` (see `GNUmakefile`). The `$$` is a `$` for `make`. The tests take about
five minutes, because the provider waits 30 seconds between the polls of a resource. Add `TF_LOG=DEBUG` to see the
calls, and read the log of Folly to see how it answered each one.

## Run the tests on GitHub

The workflow `.github/workflows/folly_acctest.yml` does the same steps. It checks out Folly, builds it, runs
`folly sync`, starts Folly, waits for `GET /__folly/health`, and runs `make testacc` for the tests in `tests.txt`. It also
sends the coverage of the run to Codecov, like the other test workflows. The tests need no secrets, so they also run on
pull requests from forks.

## What is here

| File | Content |
|---|---|
| `tests.txt` | The acceptance tests that run against Folly. |
| `folly.yaml` | The Folly configuration: the token endpoint, the resources with a lifecycle, a fixed answer, and the scenarios with their polling loops. |
| `flows/*.arazzo.yaml` | The Arazzo workflows of the scenarios. Each one describes the calls that the provider makes for one resource. |

| Test | Scenario | What it shows |
|---|---|---|
| `TestAccCloudRouterCreateOnlyRequiredParameters_PFCR` | `cloud-router` | Create, wait for `PROVISIONED`, rename (JSON Patch), delete, wait for `DEPROVISIONED`. |
| `TestAccCloudRouterCreateMixedParameters_PFCR` | `cloud-router-mixed` | Create and delete only. The flow sets the region and the metro name that the API computes from the metro code. |
| `TestAccFabricNetworkCreateOnlyRequiredParameters_PFCR` | `network` | The same lifecycle with the status in `operation.equinixStatus`, and values that the API computes (the change log). |
| `TestAccFabricNetworkCreateMixedParameters_PFCR` | `network-mixed` | Create and delete only. |
| `TestAccFabricCreateEVPTREE_Network_PFCR` | `network-evptree` | Create and delete, with the workflow of the other network create test. |
| `TestAccFabricRouteFilterPolicy_PFCR` | `route-filter` | Create and delete. The provider treats a 4xx response as deleted. |
| `TestAccFabricRouteFilterRule_PFCR` | `route-filter-rule` | A policy with a rule: create, patch the rule, delete. The rule `GET` answers 202, because the API description says so. |
| `TestAccFabricRouteAggregation_PFCR` | resource `route-aggregation` | Create, patch (rename), delete. The state changes after a read, so no workflow is needed. |
| `TestAccFabricRouteAggregationRule_PNFV` | resources `route-aggregation` and `route-aggregation-rule` | An aggregation with a rule. After a delete, the rule `GET` answers 404 with the error code that the provider waits for. |
| `TestAccFabricStream_PFCR` | `stream` | Create, change with PUT, delete. The flow sets the change log that the API computes. |
| `TestAccFabricStreamSubscription_PFCR` | `subscription-stream-1`, `-2`, `-3` | Three streams, with a scenario for each (create, delete). The subscriptions are not in a flow: the resource store answers them. |
| `TestAccFabricCreateServiceProfile_PFCR` | resource `service-profile` | Create, replace with PUT, delete. The provider sends the `ETag` of a read in `If-Match`: Folly sends the revision of the profile. Folly builds the metros from the metro codes of the ports, and the access point ids. |
| `TestAccNetworkACLTemplate` | `acl-template` | Create, replace with PUT, delete. The name has a random part, so the `match` rule uses a `regex` for the name and the fixed subnet of the second rule. |
| `TestAccDataSourceNetworkAccount_basic` | fixed `ne-accounts` | A Network Edge data source with one fixed answer. |

## Many tests in one Folly

A scenario is a template. Each create request that the scenario accepts starts a **run** of its workflow, and a request
after that goes to the run that owns the id in its path. The runs have their own position and their own loop counters,
so the tests can run in parallel in one Folly process, and one resource type can have many tests.

Two tests for one resource type often need different workflows (one renames the resource, one does not). Write one
scenario for each, and give each one a `match` rule: the create request of its test.

```yaml
- name: network
  workflow: networkLifecycle
  match:
    body: { /name: Ipwan_tf_acc_PFCR }   # JSON pointer in the request body
- name: network-mixed
  workflow: networkCreateDestroy
  match:
    body: { /name: Tf_Network_PFCR }
```

`match` also takes `query` and `header`. A value can be a regular expression, `{ regex: '^tfacc-[A-Za-z0-9]{6}$' }`, for a name with a random part. Many tests use the prefix `tfacc-`, so add a second value that is fixed in the test (for example `/inboundRules/1/subnet`). Folly refuses to start if two scenarios use the same operation and one of them
has no `match`. It also refuses to start if a step after the first one has no path parameter with a value from an earlier
step or an input, because Folly could not tell which run such a request belongs to.

## Tokens, resources, and fixed answers

Three keys of `folly.yaml` need no workflow:

- `tokens` names the operation that issues tokens (`POST /oauth2/v1/token`). With `requireToken: true`, every other request
  needs a token that Folly issued. A request with another token gets 401.
- `resources` describes the lifecycle of a resource: the state after a create (`onCreate`), the states that change after a
  number of reads (`after: { reads: 1 }`), what a delete or an update does, and the error code of a resource that is gone.
  Folly keeps the resource, so a test can run with any name, and the tests can run in any order.
- `fixed` gives one answer to every request for an operation.

See the Folly README for all the options. Use a scenario only for a flow that these keys cannot describe.

## How a request is answered

Folly answers a request from three sources, in this order:

1. **The scenario.** The workflow steps say which request comes next and what the response must say. A polling step
   (`onFailure` with `type: retry`) answers "keep waiting" for the number of requests that `loops` in `folly.yaml` sets,
   and then answers "done". The flow can also set values that the real API computes, for example
   `$response.body#/changeLog/createdBy == 'folly'`. Folly sets the field in the response.
2. **The resource store.** Folly keeps the resources that the client created during the run. A read returns the values
   that the create call sent, and a patch changes them. The state that a scenario sets stays on the resource.
3. **The spec.** Any other value comes from the example of the API description.

`tolerantReads: true` makes Folly answer a `GET` that the flow does not list from the store. The test framework
(`terraform-plugin-testing`) reads a resource between the steps of a test, and the provider does not send these reads.

## Add a test

1. Run the test against a plain Folly first (`serve` without `--config`), with `EQUINIX_API_ENDPOINT` set. Folly logs
   every request. If the test waits ten minutes, the provider waits for a state that the spec example does not have: write a flow.
2. Write the flow in `flows/`. Use the step names of an existing flow, and the `operationId` values of the API
   description. Folly refuses to start, and names the problem, if the flow does not match the specs.
3. Add a scenario to `folly.yaml`, with an entry in `loops` for every polling step.
4. Add the test name to `tests.txt`. If another test uses the same resource type, give both scenarios a `match` rule.

## Known limits

- Search responses (`POST .../search`) are not built from the store yet.
- Folly validates requests against the API description. A test that sends a value that the description does not list
  (for example a device type code that is missing from an enum) fails with the documented 400. That is a gap in the
  description, and Folly shows it.
- Tests that need values from outside the request (the region of a metro, for example) need a literal value in the flow.
- Two tests with the same create request cannot run at the same time in one Folly. They cannot be told apart until the
  create answer gives each one its id. This only matters if both need different workflows.

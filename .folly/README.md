# Acceptance tests against Folly

[Folly](https://github.com/equinix-labs/folly) is a mock of the Equinix APIs. It reads the API descriptions of the
[Equinix API catalog](https://docs.equinix.com/.well-known/api-catalog), validates every request and response against
them, and answers as `folly.yaml` says: resources with a lifecycle, tokens, and (for one resource type) a deprecated
[Arazzo](https://spec.openapis.org/arazzo/latest.html) flow.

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
| `folly.yaml` | The Folly configuration: the token endpoint, the resources with a lifecycle, a fixed answer, and the flows for the networks. |
| `flows/fabric-network.arazzo.yaml` | The only Arazzo workflow. It describes the calls that the provider makes for a network. See "Why the networks still use a flow". |

| Test | Folly entry | What it shows |
|---|---|---|
| `TestAccCloudRouterCreateOnlyRequiredParameters_PFCR`, `TestAccCloudRouterCreateMixedParameters_PFCR` | resource `cloud-router` | Create, wait for `PROVISIONED`, rename (JSON Patch), delete, wait for `DEPROVISIONED`. The tests send the region and the metro name that they check, and the store returns them. |
| `TestAccFabricNetworkCreateOnlyRequiredParameters_PFCR`, `TestAccFabricNetworkCreateMixedParameters_PFCR`, `TestAccFabricCreateEVPTREE_Network_PFCR` | flows `network`, `network-mixed`, `network-evptree` | The status is in `operation.equinixStatus`, and the API computes the change log. |
| `TestAccFabricRouteFilterPolicy_PFCR` | resource `route-filter` | Create and delete. `onCreate` sets the values that the API computes (`notMatchedRuleAction`, `rulesCount`). |
| `TestAccFabricRouteFilterRule_PFCR` | resources `route-filter` and `route-filter-rule` | A policy with a rule: create, patch the rule, delete. The rule `GET` answers 202, because the API description says so. |
| `TestAccFabricRouteAggregation_PFCR` | resource `route-aggregation` | Create, patch (rename), delete. |
| `TestAccFabricRouteAggregationRule_PNFV` | resources `route-aggregation` and `route-aggregation-rule` | An aggregation with a rule. After a delete, the rule `GET` answers 404 with the error code that the provider waits for. |
| `TestAccFabricStream_PFCR` | resource `stream` | Create, change with PUT, delete. `onCreate` sets the change log that the API computes. |
| `TestAccFabricStreamSubscription_PFCR` | resource `stream` | Three streams. The subscriptions use the resource store. |
| `TestAccFabricCreateServiceProfile_PFCR` | resource `service-profile` | Create, replace with PUT, delete. The provider sends the `ETag` of a read in `If-Match`: Folly sends the revision of the profile. Folly builds the metros from the metro codes of the ports, and the access point ids. |
| `TestAccNetworkACLTemplate` | none | Create, replace with PUT, delete. The resource store and the spec answer all the calls. |
| `TestAccDataSourceNetworkAccount_basic` | `fixed` | A Network Edge data source with one fixed answer. See "Settings that we cannot adopt". |

## Many tests in one Folly

Folly keeps each resource that a test creates, and the state of each resource changes with the requests for it. So the
tests run in parallel in one Folly process, and one resource type can have many tests. A test needs no `match` rule and
no name pattern.

Only the network flows need a `match` rule: the create request of the test. Each `match` starts the run of its own flow.

```yaml
flows:
  - name: network
    workflow: networkLifecycle
    match:
      body: { /name: Ipwan_tf_acc_PFCR }   # JSON pointer in the request body
```

## Tokens, resources, and fixed answers

These keys of `folly.yaml` need no workflow:

- `tokens` names the operation that issues tokens (`POST /oauth2/v1/token`). With `requireToken: true`, every other request
  needs a token that Folly issued. A request with another token gets 401.
- `resources` describes the lifecycle of a resource: the values of a new resource (`onCreate`), the states that change after a
  number of reads (`after: { reads: 1 }`), what a delete or an update does, and the error code of a resource that is gone.
- `fixed` gives one answer to every request for an operation. Folly deprecates it.

See the Folly README for all the options.

## How a request is answered

Folly answers a request from these sources, in this order:

1. **The token check and `fixed`.**
2. **A flow.** Only the network requests. The workflow steps say which request comes next. A polling step answers "keep
   waiting" for the number of requests that `loops` sets, and then answers "done".
3. **The resource store and the lifecycle.** Folly keeps the resources that the client created. A read returns the values
   that the create call sent, and a patch changes them. The lifecycle sets the state.
4. **The spec.** Any other value comes from the example of the API description.

## Add a test

1. Run the test against a plain Folly first (`serve` without `--config`), with `EQUINIX_API_ENDPOINT` set. Folly logs
   every request. If the test waits ten minutes, the provider waits for a state that the spec example does not have.
2. Add a `resources` entry for the collection, with `onCreate` and a `lifecycle` (copy `route-filter`). Add the values that
   the API computes to `onCreate`.
3. Add the test name to `tests.txt`.

## Settings that we cannot adopt

Folly now prefers `resources`, `seed`, `lists`, and scenario files to flows and `fixed`. These two cases still use the old settings.

- **Networks use a flow.** The provider waits for `operation.equinixStatus`. `stateProperty` of a `resources` entry names a
  property at the top level of the resource, and `onCreate` replaces a whole top-level value. So a lifecycle cannot set a
  nested state. The store knows a deleted state only for a top-level `state` or `status` property (by the Folly source, not
  tested here). So a network without a flow would have no `DEPROVISIONED` status after a delete. Remove the flows when a
  `resources` entry accepts a pointer to a nested state property.
- **The network account data source uses `fixed`.** The provider reads the property `accounts` of the response. The spec
  describes the list in the property `data`, so Folly refuses a list rule with `items: /accounts`. A seed and a list rule
  would give a response that the provider cannot read. Remove `fixed` when the provider or the spec changes.

## Known limits

- Search responses (`POST .../search`) are not built from the store yet.
- Folly validates requests against the API description. A test that sends a value that the description does not list
  (for example a device type code that is missing from an enum) fails with the documented 400. That is a gap in the
  description, and Folly shows it.
- `onCreate` replaces a value that the request also sends. The tests do not send `state`, `notMatchedRuleAction`, `rulesCount`, or `changeLog`.
- A test that needs a computed value inside an object that the request sends (the region of a metro, for example) must send
  the value. `onCreate` cannot set one nested value, and `compute` fills lists only.

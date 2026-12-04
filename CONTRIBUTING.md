# Contributing

Thanks for helping with the OpenStack provider. This page covers how to build
and test the provider and the conventions we follow. If something is unclear,
open an issue or ask in your pull request.

## Before you start

- All API calls go through [Gophercloud](https://github.com/gophercloud/gophercloud).
  A new feature or a fix in an API call usually has to land in Gophercloud
  first. Ask in an issue if you are not sure.
- Keep a pull request to one change. Bigger work is easier to review as a
  series of small PRs.
- Don't edit `CHANGELOG.md`. Maintainers write it when releasing, see
  [RELEASE.md](RELEASE.md).

## Building

You need [Go](https://go.dev/doc/install) (version from `go.mod`) and
[Terraform](https://developer.hashicorp.com/terraform/install) or
[OpenTofu](https://opentofu.org/docs/intro/install).

```shell
make build     # builds ./terraform-provider-openstack
make install   # installs it into $GOPATH/bin
```

To try a local build against a cloud, point Terraform at it with a
`dev_overrides` block in `~/.terraformrc` (or the file in
`TF_CLI_CONFIG_FILE`) and skip `terraform init`:

```hcl
provider_installation {
  dev_overrides {
    "registry.terraform.io/terraform-provider-openstack/openstack" = "/path/to/directory/with/the/binary"
  }
  direct {}
}
```

## Checks to run before a PR

| What | Command | Notes |
| ---- | ------- | ----- |
| Unit tests | `make test` | Acceptance tests are skipped without `TF_ACC`. CI runs `./scripts/unittest.sh`, which runs `TestUnit*` five times. |
| Acceptance suite check | `make check-suites` | Every acceptance test must belong to exactly one suite, see below. |
| Go lint | `make lint` | [golangci-lint](https://golangci-lint.run) v2, same version as `.github/workflows/golangci-lint.yml`. `make fmt` fixes formatting. |
| Go vet | `make vet` | |
| Markdown lint | `make lint-markdown` | Needs `npm install -g markdownlint-cli2`. Checks all `*.md`, including `docs/`. |
| Workflow lint | `zizmor .github/workflows` | Only when changing workflows. [zizmor](https://docs.zizmor.sh) runs in CI. |

## Acceptance tests

Acceptance tests create real resources, so run them against a test cloud, not
production. CI uses [DevStack](https://docs.openstack.org/devstack/latest/)
with one workflow per service in `.github/workflows/functional-*.yml`. Use the
workflow of the service you change as a reference for which DevStack plugins
and settings it needs.

### Running them against DevStack

`scripts/stackenv.sh` creates the resources the tests expect (flavors, images,
networks, ...) on the first call and exports their IDs and the credentials of
the given user:

```shell
export DEVSTACK_PATH=/opt/stack/devstack    # default
export OS_DNS_ENVIRONMENT=1                 # the service gates you need, see below
source scripts/stackenv.sh demo             # or admin

# one test
make testacc TEST=./openstack TESTARGS="-run=TestAccDNSV2Zone_basic -count=1"

# a whole suite, as CI runs it: admin pass, then demo pass
ACCEPTANCE_SUITE=dns ./scripts/acceptancetest.sh
```

The IDs are kept in `${DEVSTACK_PATH}/tpo-acceptance.env`. Delete that file
after re-stacking, or after setting a gate that needs extra setup
(`OS_LB_ENVIRONMENT`).

### Running them against another cloud

Without DevStack, source your cloud's `openrc` and set at least:

- `OS_IMAGE_ID` or `OS_IMAGE_NAME`: an existing image
- `OS_FLAVOR_ID` or `OS_FLAVOR_NAME`: an existing flavor
- `OS_NETWORK_ID`: a tenant network for instances and ports
- `OS_EXTGW_ID` and `OS_POOL_NAME`: the ID and name of the external network

`scripts/stackenv.sh` shows the full list the CI sets.

### Debugging

```shell
TF_LOG=DEBUG OS_DEBUG=1 make testacc TEST=./openstack TESTARGS="-run=TestAccComputeV2Keypair_basic -count=1"
```

`OS_DEBUG=1` logs the HTTP requests to OpenStack. In CI, failed jobs upload
the test log and the DevStack service logs as artifacts.

### Suites, users and gates

- Tests are named `TestAcc<Service>V<version><Resource>_<case>`, for example
  `TestAccComputeV2Keypair_basic`. Data source tests use
  `TestAcc<Service>V<version><Resource>DataSource_<case>`. Unit tests start with
  `TestUnit`.
- `scripts/acceptance-suites` maps test name prefixes to suites. Each
  functional workflow runs one or more suites through `ACCEPTANCE_SUITE`. A new
  service needs a suite line there and a workflow that runs it.
- Every suite runs twice: once as `admin` and once as `demo`. Each test must
  call `testAccPreCheckAdminOnly(t)` or `testAccPreCheckNonAdminOnly(t)` so it
  runs in exactly one of them. Use the demo user unless the API needs admin.
- Services that are not in every cloud are gated by an `OS_*_ENVIRONMENT`
  variable and a `testAccPreCheck<Service>(t)` helper in
  `openstack/provider_test.go`. The test is skipped when the variable is unset.

## Writing tests

These build on the
[HashiCorp testing patterns](https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns).

- **One basic test per resource** that creates the resource with a common
  configuration and checks its attributes. Add an update step in the same test
  when the resource supports updates.
- **Import is a step in the basic test**, right after the create step:
  `ImportState: true`, `ImportStateVerify: true`, and
  `ImportStateVerifyIgnore` for fields the API doesn't return (secrets,
  write-only fields). Don't add separate `import_*_test.go` files.
- **Data sources get their own tests and configs.** Don't add a data source
  block to a resource test, so a change to one can't silently change what the
  other tests.
- **Always set `CheckDestroy`**, and check that the resource exists in the
  first step (`testAccCheck...Exists`).
- **Use the environment for shared objects**: `osNetworkID`, `osImageID`,
  `osFlavorID`, `osExtGwID`, ... instead of names.
- **Values from an earlier check** (for example an ID read by an `Exists`
  check) must be compared with `TestCheckResourceAttrPtr`. A plain
  `TestCheckResourceAttr` reads the value when the test case is built, before
  the check has run.

### Parallel tests

Most tests use `resource.ParallelTest`. Each workflow sets how many run at
once with `ACCEPTANCE_TESTS_PARALLELISM`. Sequential tests (`resource.Test`)
run first, then the parallel ones. A new test should be parallel unless it:

- changes something shared by the whole cloud or project: Keystone endpoints
  and services, host aggregates, quotas of an existing project, default subnet
  pools or QoS policies, segment ranges, provider or external networks, RBAC
  policies;
- looks something up by an attribute other tests may also use: a fixed name,
  tag, CIDR or description, or a data source without filters;
- creates resources outside Terraform with a fixed name.

Give anything with a unique name (per user, project or cloud) a random name:
keypairs, flavors, volume and share types, projects, users, and everything a
test looks up by name.

```go
name := acctest.RandomWithPrefix("tf-acc-keypair")
```

## Code conventions

- **Set the ID as soon as the resource exists**, before waiting for it to
  become active, so a failed wait doesn't leave an untracked resource.
- **Treat a 404 on delete as success**, with `CheckDeleted`.
- **Nested blocks in data sources are `Computed` only.** If any field of a
  `TypeSet` block is `Optional`, the SDK hashes set elements on that field
  alone, and elements that differ only in computed fields collapse into one.
- **Every resource and data source has a page in `docs/`.** Update it in the
  same PR.

## Commits and pull requests

- Commit titles are `<area>: <what changed>`, for example
  `lb: fix pool data source showing only one member`,
  `tests(dns): run tests in parallel` or `ci: ...`. The body says why.
- Link the issue (`Fixes #123`) and fill in the PR template.
- A PR runs the functional workflows of the services it touches. Maintainers
  can run any workflow by hand from the Actions tab.

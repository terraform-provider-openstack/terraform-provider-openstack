# Terraform OpenStack Provider

The **Terraform OpenStack Provider** allows you to manage OpenStack resources using Terraform or OpenTofu.

## Using the provider

For usage instructions and examples, refer to the documentation:

- [Terraform Registry](https://registry.terraform.io/providers/terraform-provider-openstack/openstack/latest/docs)
- [OpenTofu Registry](https://search.opentofu.org/provider/terraform-provider-openstack/openstack/latest)
- Or browse the [documentation in this repository](docs/index.md)

## Developing the provider

You need [Go](https://go.dev/doc/install) (version from `go.mod`) and
[Terraform](https://developer.hashicorp.com/terraform/install) or
[OpenTofu](https://opentofu.org/docs/intro/install).

```shell
git clone https://github.com/terraform-provider-openstack/terraform-provider-openstack.git
cd terraform-provider-openstack
make build
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to run the tests and the
conventions we follow, and [RELEASE.md](RELEASE.md) for how to release.

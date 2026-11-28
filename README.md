# tofuinit

A small CLI that creates a new [OpenTofu](https://opentofu.org) module with the standard file layout, so you don't have to set it up by hand each time.

## Install

With Homebrew (macOS and Linux):

```sh
brew install phillip-bailey/tools/tofuinit
```

Or download a binary for macOS, Linux or Windows from the [releases page](https://github.com/phillip-bailey/tofuinit/releases), or build from source (Go 1.26+):

```sh
git clone https://github.com/phillip-bailey/tofuinit && cd tofuinit && make build
```

## Usage

```sh
tofuinit <module_name>
```

This creates a new directory named `<module_name>`. It stops with an error if the directory already exists, so existing files are never overwritten.

```
mymodule
├── .gitignore         # ignores .terraform/, state, plans, *.tfvars, lock file
├── README.md
├── main.tf
├── variables.tf
├── outputs.tf
├── versions.tf        # required_version >= 1.6.0 and required_providers
├── docs
│   └── README.md
├── examples
│   └── README.md
└── tests
    └── main.tftest.hcl  # a plan-only test, ready for `tofu test`
```

The generated module passes `tofu fmt`, `tofu validate` and `tofu test` as-is, and stays readable by Terraform.

## Development

```sh
make test    # gofmt, then go test
make build   # builds ./tofuinit
```

Contributions are welcome. Please open an issue or pull request on GitHub.

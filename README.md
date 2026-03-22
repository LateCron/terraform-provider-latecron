# Terraform Provider for LateCron

Manage cron job monitors, scheduled monitors, and alert channels on [LateCron](https://latecron.dev) using Terraform.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) 1.0+
- [Go](https://go.dev/doc/install) 1.21+ (only needed for building from source)

## Installation

```hcl
terraform {
  required_providers {
    latecron = {
      source  = "LateCron/latecron"
      version = "~> 0.1"
    }
  }
}
```

## Provider Configuration

```hcl
provider "latecron" {
  api_key = var.latecron_api_key
}
```

The API key can also be set via the `LATECRON_API_KEY` environment variable. If both are set, the provider attribute takes precedence.

## Quick Example

```hcl
# A passive monitor that your cron job pings on completion
resource "latecron_monitor" "db_backup" {
  name         = "db-backup"
  interval     = "1h"
  grace_period = 15
}

# A scheduled monitor that LateCron calls on a schedule
resource "latecron_scheduled_monitor" "nightly_report" {
  name         = "nightly-report"
  interval     = "1d"
  grace_period = 15
  target_url   = "https://api.example.com/reports/generate"
}

output "ping_url" {
  value = latecron_monitor.db_backup.ping_url
}
```

## Resources

- `latecron_monitor` -- passive cron job monitor (ping-based)
- `latecron_scheduled_monitor` -- scheduled monitor (LateCron calls your endpoint)
- `latecron_alert_channel` -- notification channel for monitor alerts

## Data Sources

- `latecron_monitor` -- look up a single monitor by ID
- `latecron_monitors` -- list all monitors

## Documentation

- [Full provider documentation on the Terraform Registry](https://registry.terraform.io/providers/LateCron/latecron/latest/docs)
- [Terraform provider guide](https://latecron.dev/terraform)

## Building from Source

```sh
go install github.com/LateCron/terraform-provider-latecron@latest
```

## Contributing

Issues and pull requests are welcome.

## License

[MPL-2.0](LICENSE)

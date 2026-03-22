# Slack alert channel
resource "latecron_alert_channel" "slack" {
  type    = "slack"
  enabled = true

  slack {
    webhook_url = var.slack_webhook_url
  }
}

# Webhook alert channel
resource "latecron_alert_channel" "webhook" {
  type    = "webhook"
  enabled = true

  webhook {
    url = "https://example.com/alerts"
    headers = {
      X-Secret = var.webhook_secret
    }
  }
}

# PagerDuty alert channel
resource "latecron_alert_channel" "pagerduty" {
  type    = "pagerduty"
  enabled = true

  pagerduty {
    routing_key = var.pagerduty_routing_key
  }
}

# SMS alert channel
resource "latecron_alert_channel" "sms" {
  type    = "sms"
  enabled = true

  sms {
    phone_number = "+14155551234"
  }
}

variable "slack_webhook_url" {
  type      = string
  sensitive = true
}

variable "webhook_secret" {
  type      = string
  sensitive = true
}

variable "pagerduty_routing_key" {
  type      = string
  sensitive = true
}

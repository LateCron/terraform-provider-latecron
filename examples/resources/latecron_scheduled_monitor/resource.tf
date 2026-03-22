resource "latecron_scheduled_monitor" "nightly_report" {
  name           = "nightly-report"
  interval       = "1d"
  grace_period   = 15
  target_url     = "https://api.example.com/reports/generate"
  target_method  = "POST"
  target_headers = {
    Authorization = "Bearer ${var.report_api_key}"
    Content-Type  = "application/json"
  }
  target_body   = jsonencode({ format = "pdf" })
  retry_enabled = true
}

variable "report_api_key" {
  type      = string
  sensitive = true
}

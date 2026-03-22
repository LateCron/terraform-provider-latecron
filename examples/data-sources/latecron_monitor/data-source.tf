data "latecron_monitor" "existing" {
  name = "db-backup"
}

output "monitor_status" {
  value = data.latecron_monitor.existing.status
}

output "ping_url" {
  value = data.latecron_monitor.existing.ping_url
}

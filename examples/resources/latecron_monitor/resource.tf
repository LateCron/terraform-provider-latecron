resource "latecron_monitor" "db_backup" {
  name         = "db-backup"
  interval     = "1h"
  grace_period = 15
}

output "ping_url" {
  value = latecron_monitor.db_backup.ping_url
}

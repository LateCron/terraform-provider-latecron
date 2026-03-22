data "latecron_monitors" "all" {}

data "latecron_monitors" "down" {
  status = "down"
}

output "total_monitors" {
  value = length(data.latecron_monitors.all.monitors)
}

output "down_monitors" {
  value = [for m in data.latecron_monitors.down.monitors : m.name]
}

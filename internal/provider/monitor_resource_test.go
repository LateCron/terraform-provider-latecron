package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccMonitorResource_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccMonitorResourceConfig("tf-test-basic", "1h", 15),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("latecron_monitor.test", "name", "tf-test-basic"),
					resource.TestCheckResourceAttr("latecron_monitor.test", "interval", "1h"),
					resource.TestCheckResourceAttr("latecron_monitor.test", "grace_period", "15"),
					resource.TestCheckResourceAttrSet("latecron_monitor.test", "id"),
					resource.TestCheckResourceAttrSet("latecron_monitor.test", "slug"),
					resource.TestCheckResourceAttrSet("latecron_monitor.test", "ping_url"),
				),
			},
			{
				ResourceName:      "latecron_monitor.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccMonitorResourceConfig("tf-test-basic", "2h", 30),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("latecron_monitor.test", "interval", "2h"),
					resource.TestCheckResourceAttr("latecron_monitor.test", "grace_period", "30"),
				),
			},
		},
	})
}

func testAccMonitorResourceConfig(name, interval string, gracePeriod int) string {
	return fmt.Sprintf(`
resource "latecron_monitor" "test" {
  name         = %q
  interval     = %q
  grace_period = %d
}
`, name, interval, gracePeriod)
}

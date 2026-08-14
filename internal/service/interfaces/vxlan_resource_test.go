package interfaces_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccInterfacesVxlanResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccVxlanResourceConfig(100, "127.0.0.1", "127.0.0.2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_interfaces_vxlan.test", "id"),
					resource.TestCheckResourceAttrSet("opnsense_interfaces_vxlan.test", "device_id"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vxlan.test", "vxlan_id", "100"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vxlan.test", "local", "127.0.0.1"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vxlan.test", "remote", "127.0.0.2"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_interfaces_vxlan.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccVxlanResourceConfig(100, "127.0.0.1", "127.0.0.3"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_vxlan.test", "vxlan_id", "100"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vxlan.test", "local", "127.0.0.1"),
					resource.TestCheckResourceAttr("opnsense_interfaces_vxlan.test", "remote", "127.0.0.3"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func TestAccInterfacesVxlanResource_HighVni(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccVxlanResourceConfig(16777215, "127.0.0.1", "127.0.0.2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_vxlan.test", "vxlan_id", "16777215"),
				),
			},
		},
	})
}

func testAccVxlanResourceConfig(vxlanId int, local string, remote string) string {
	return fmt.Sprintf(`
resource "opnsense_interfaces_vxlan" "test" {
  vxlan_id = %[1]d
  local    = %[2]q
  remote   = %[3]q
}
`, vxlanId, local, remote)
}

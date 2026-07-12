package provider

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// testAccProtoV6ProviderFactories는 acceptance test가 provider를 in-process로
// 띄우도록 한다. New("test")()는 테스트용 version을 주입한 provider 인스턴스다.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"filegate": providerserver.NewProtocol6WithError(New("test")()),
}

func testAccPreCheck(t *testing.T) {
	if os.Getenv("FILEGATE_ENDPOINT") == "" {
		t.Fatal("FILEGATE_ENDPOINT must be set for acceptance tests")
	}
	if os.Getenv("FILEGATE_OPERATOR_TOKEN") == "" {
		t.Fatal("FILEGATE_OPERATOR_TOKEN must be set for acceptance tests")
	}
}

// TF_ACC 미설정 시 resource.Test가 자동으로 skip한다 — 유닛 테스트에서 통과한다.
func TestAccStorageS3Resource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "filegate_storage_s3" "test" {
  id               = "acc-test-s3"
  endpoint         = "http://127.0.0.1:9000"
  region           = "us-east-1"
  bucket           = "filegate-std"
  force_path_style = true
  access_key       = "filegate"
  secret_key       = "filegate-secret"
  capacity_bytes   = 1073741824
}
`,
			},
		},
	})
}

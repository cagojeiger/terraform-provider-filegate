// terraform-provider-filegate — filegate 운영자 API의 번역기 (spec 01).
// 등록부의 정본은 filegate DB다. 이 provider는 선언(.tf)과 등록부를
// 맞추는 얇은 클라이언트일 뿐, 자체 상태를 갖지 않는다.
package main

//go:generate go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-name filegate

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/cagojeiger/terraform-provider-filegate/internal/provider"
)

// version은 빌드 시 goreleaser의 ldflags로 주입된다 (기본값 "dev").
var version = "dev"

func main() {
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/cagojeiger/filegate",
	})
	if err != nil {
		log.Fatal(err)
	}
}

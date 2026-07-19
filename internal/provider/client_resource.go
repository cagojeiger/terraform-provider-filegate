package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// filegate_client — 서비스 신원이자 곧 S3 버킷 (spec 01). client의 id가 버킷이며,
// 파일이 놓일 base storage를 storage_id로 소유한다.
// 파일이 남아 있으면 destroy가 409로 거부된다 — TF 의존 순서가 지켜준다.
type clientResource struct {
	client *apiClient
}

var _ resource.ResourceWithImportState = (*clientResource)(nil)

func NewClientResource() resource.Resource {
	return &clientResource{}
}

type clientResourceModel struct {
	ID        types.String `tfsdk:"id"`
	StorageID types.String `tfsdk:"storage_id"`
}

func (r *clientResource) Metadata(
	_ context.Context,
	request resource.MetadataRequest,
	response *resource.MetadataResponse,
) {
	response.TypeName = request.ProviderTypeName + "_client"
}

func (r *clientResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	response *resource.SchemaResponse,
) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	response.Schema = schema.Schema{
		Description: "filegate를 쓰는 서비스의 등록 단위. id가 곧 S3 버킷이고, base storage를 소유한다.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:      true,
				Description:   "안정 슬러그이자 곧 S3 버킷 이름 (생성 후 불변 — 바꾸면 재생성).",
				PlanModifiers: replace,
			},
			"storage_id": schema.StringAttribute{
				Required:      true,
				Description:   "이 client의 base storage. 파일이 놓일 저장 공간이다 (생성 후 불변 — 바꾸면 재생성).",
				PlanModifiers: replace,
			},
		},
	}
}

func (r *clientResource) Configure(
	_ context.Context,
	request resource.ConfigureRequest,
	response *resource.ConfigureResponse,
) {
	r.client = configureAPIClient(request, response)
}

func (r *clientResource) Create(
	ctx context.Context,
	request resource.CreateRequest,
	response *resource.CreateResponse,
) {
	var plan clientResourceModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	body := map[string]string{
		"id":         plan.ID.ValueString(),
		"storage_id": plan.StorageID.ValueString(),
	}
	if _, err := r.client.do(ctx, http.MethodPost, "/api/admin/v1/clients", body, nil); err != nil {
		response.Diagnostics.AddError("client registration failed", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *clientResource) Read(
	ctx context.Context,
	request resource.ReadRequest,
	response *resource.ReadResponse,
) {
	var state clientResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	var remote struct {
		StorageID string `json:"storage_id"`
	}
	status, err := r.client.do(
		ctx, http.MethodGet, "/api/admin/v1/clients/"+url.PathEscape(state.ID.ValueString()), nil, &remote,
	)
	if status == http.StatusNotFound {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("client read failed", err.Error())
		return
	}
	state.StorageID = types.StringValue(remote.StorageID)
	response.Diagnostics.Append(response.State.Set(ctx, state)...)
}

// id·storage_id 모두 불변이라 갱신할 것이 없다 — 변경은 RequiresReplace가 재생성으로 푼다.
func (r *clientResource) Update(
	_ context.Context,
	_ resource.UpdateRequest,
	response *resource.UpdateResponse,
) {
	response.Diagnostics.AddError(
		"unreachable update",
		"filegate_client has no updatable attribute",
	)
}

func (r *clientResource) Delete(
	ctx context.Context,
	request resource.DeleteRequest,
	response *resource.DeleteResponse,
) {
	var state clientResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	path := "/api/admin/v1/clients/" + url.PathEscape(state.ID.ValueString())
	if _, err := r.client.do(ctx, http.MethodDelete, path, nil, nil); err != nil {
		// file이 남아 있으면 filegate가 409로 거부한다.
		response.Diagnostics.AddError("client delete failed", err.Error())
	}
}

// id로 import하면 Read가 storage_id를 다시 읽어 채운다.
func (r *clientResource) ImportState(
	ctx context.Context,
	request resource.ImportStateRequest,
	response *resource.ImportStateResponse,
) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}

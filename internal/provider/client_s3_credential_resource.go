package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// filegate_client_s3_credential — 서비스가 자기 S3 SDK를 filegate에 그대로
// 겨눌 때 쓰는 자격증명 발급 (spec 03). 서비스는 벤더 키를 모르고 이 키로만
// 인증한다 — filegate가 검증하고 벤더로 중계한다. access_key_id·secret_key는
// 서버가 생성하며(입력 없음), secret은 발급 응답에서 딱 한 번 나간다.
// 회전 = 자격증명 추가·삭제이므로 모든 속성이 불변(재생성)이다.
type clientS3CredentialResource struct {
	client *apiClient
}

func NewClientS3CredentialResource() resource.Resource {
	return &clientS3CredentialResource{}
}

type clientS3CredentialResourceModel struct {
	ClientID    types.String `tfsdk:"client_id"`
	AccessKeyID types.String `tfsdk:"access_key_id"`
	SecretKey   types.String `tfsdk:"secret_key"`
}

// 발급 응답 모양 (admin/clients.rs의 S3CredentialOut와 일치).
type s3CredentialAPIModel struct {
	AccessKeyID string `json:"access_key_id"`
	SecretKey   string `json:"secret_key"`
}

func (r *clientS3CredentialResource) Metadata(
	_ context.Context,
	request resource.MetadataRequest,
	response *resource.MetadataResponse,
) {
	response.TypeName = request.ProviderTypeName + "_client_s3_credential"
}

func (r *clientS3CredentialResource) Schema(
	_ context.Context,
	_ resource.SchemaRequest,
	response *resource.SchemaResponse,
) {
	keepKnown := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	response.Schema = schema.Schema{
		Description: "서비스가 무수정 S3 SDK로 filegate에 접근할 때 쓰는 SigV4 자격증명 발급. " +
			"서비스는 벤더 키를 모르고 이 키로만 인증한다 — filegate가 검증·중계한다. " +
			"두 값 모두 filegate가 생성하며 secret_key는 발급 시 한 번만 노출된다.",
		Attributes: map[string]schema.Attribute{
			"client_id": schema.StringAttribute{
				Required:    true,
				Description: "이 자격증명을 소유할 클라이언트 슬러그 (생성 후 불변 — 바꾸면 재생성).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"access_key_id": schema.StringAttribute{
				Computed:      true,
				Description:   "filegate가 생성한 공개 access key id — SigV4 Credential에 쓴다.",
				PlanModifiers: keepKnown,
			},
			"secret_key": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
				Description: "filegate가 생성한 SigV4 secret. 발급 시 한 번만 노출되고 " +
					"암호화 보관되어 다시 읽을 수 없다 — state에만 남는다.",
				PlanModifiers: keepKnown,
			},
		},
	}
}

func (r *clientS3CredentialResource) Configure(
	_ context.Context,
	request resource.ConfigureRequest,
	response *resource.ConfigureResponse,
) {
	r.client = configureAPIClient(request, response)
}

func (r *clientS3CredentialResource) credentialsPath(clientID string) string {
	return "/api/admin/v1/clients/" + url.PathEscape(clientID) + "/s3-credentials"
}

func (r *clientS3CredentialResource) Create(
	ctx context.Context,
	request resource.CreateRequest,
	response *resource.CreateResponse,
) {
	var plan clientS3CredentialResourceModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	// 입력 본문 없음 — 서버가 access_key_id·secret_key를 생성해 돌려준다.
	var issued s3CredentialAPIModel
	path := r.credentialsPath(plan.ClientID.ValueString())
	if _, err := r.client.do(ctx, http.MethodPost, path, nil, &issued); err != nil {
		response.Diagnostics.AddError("s3 credential issuance failed", err.Error())
		return
	}

	plan.AccessKeyID = types.StringValue(issued.AccessKeyID)
	plan.SecretKey = types.StringValue(issued.SecretKey)
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *clientS3CredentialResource) Read(
	ctx context.Context,
	request resource.ReadRequest,
	response *resource.ReadResponse,
) {
	var state clientS3CredentialResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	// 목록 API는 access_key_id 배열만 준다 (secret은 다시 읽을 수 없다).
	var ids []string
	status, err := r.client.do(
		ctx, http.MethodGet, r.credentialsPath(state.ClientID.ValueString()), nil, &ids,
	)
	if status == http.StatusNotFound {
		// 클라이언트 자체가 사라졌다 — 자격증명도 없다.
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("s3 credential read failed", err.Error())
		return
	}

	// 우리 access_key_id가 목록에 없으면 폐기된 것 — 재생성 계획이 서게 한다.
	want := state.AccessKeyID.ValueString()
	for _, id := range ids {
		if id == want {
			return // secret_key는 state 값을 유지한다.
		}
	}
	response.State.RemoveResource(ctx)
}

// 모든 속성이 불변(RequiresReplace 또는 Computed)이라 도달하지 않는다.
func (r *clientS3CredentialResource) Update(
	_ context.Context,
	_ resource.UpdateRequest,
	response *resource.UpdateResponse,
) {
	response.Diagnostics.AddError(
		"unreachable update",
		"filegate_client_s3_credential has no updatable attribute",
	)
}

func (r *clientS3CredentialResource) Delete(
	ctx context.Context,
	request resource.DeleteRequest,
	response *resource.DeleteResponse,
) {
	var state clientS3CredentialResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	path := r.credentialsPath(state.ClientID.ValueString()) +
		"/" + url.PathEscape(state.AccessKeyID.ValueString())
	if _, err := r.client.do(ctx, http.MethodDelete, path, nil, nil); err != nil {
		response.Diagnostics.AddError("s3 credential delete failed", err.Error())
	}
}

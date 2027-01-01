package resources

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vpnmirror/terraform-provider-aeza/internal/aeza"
	"strconv"
)

type ActionModel struct {
	ID        types.String `tfsdk:"id"`
	ServiceID types.Int64  `tfsdk:"service_id"`
	Action    types.String `tfsdk:"action"`
}
type ServiceAction struct {
	client interface {
		ControlService(context.Context, int64, string) error
	}
}

func NewServiceAction() resource.Resource { return &ServiceAction{} }
func (r *ServiceAction) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service_action"
}
func (r *ServiceAction) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Performs an explicit Aeza service lifecycle action. Use a unique id to repeat intentionally.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Required: true}, "service_id": schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}}, "action": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, Description: "resume, suspend, or restart"}}}
}
func (r *ServiceAction) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*aeza.Client)
	}
}
func (r *ServiceAction) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var d ActionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.ControlService(ctx, d.ServiceID.ValueInt64(), d.Action.ValueString()); err != nil {
		resp.Diagnostics.AddError("Aeza service action failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, d)...)
}
func (r *ServiceAction) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var d ActionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &d)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, d)...)
}
func (r *ServiceAction) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.Create(ctx, resource.CreateRequest{Plan: req.Plan}, &resource.CreateResponse{State: resp.State, Diagnostics: resp.Diagnostics})
}
func (r *ServiceAction) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
}
func (r *ServiceAction) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

var _ = strconv.IntSize

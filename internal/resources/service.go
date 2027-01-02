package resources

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vpnmirror/terraform-provider-aeza/internal/aeza"
	"strconv"
	"time"
)

type ServiceModel struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	ProductID     types.Int64  `tfsdk:"product_id"`
	PaymentMethod types.String `tfsdk:"payment_method"`
	PaymentTerm   types.String `tfsdk:"payment_term"`
	TermCount     types.Int64  `tfsdk:"term_count"`
	AutoProlong   types.Bool   `tfsdk:"auto_prolong"`
	Parameters    types.Map    `tfsdk:"parameters"`
	SSHKeyIDs     types.List   `tfsdk:"ssh_key_ids"`
	Status        types.String `tfsdk:"status"`
	IP            types.String `tfsdk:"ip"`
	CreatedAt     types.String `tfsdk:"created_at"`
	ExpiresAt     types.String `tfsdk:"expires_at"`
	AllowDestroy  types.Bool   `tfsdk:"allow_destroy"`
}
type Service struct{ client *aeza.Client }

func NewService() resource.Resource { return &Service{} }
func (r *Service) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service"
}
func (r *Service) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Manages one Aeza VPS/service. Creation and deletion may create billing operations.", Attributes: map[string]schema.Attribute{
		"id": schema.StringAttribute{Computed: true}, "name": schema.StringAttribute{Required: true}, "product_id": schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}}, "payment_method": schema.StringAttribute{Optional: true, Computed: true, Description: "Payment method used for purchase, for example balance.", Default: stringdefault.StaticString("balance"), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}, "payment_term": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("month"), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}, "term_count": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(1), PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}}, "auto_prolong": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)}, "parameters": schema.MapAttribute{Optional: true, ElementType: types.StringType, Description: "Provider-specific service parameters. Use JSON-compatible string values."}, "ssh_key_ids": schema.ListAttribute{Optional: true, ElementType: types.Int64Type, PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplace()}}, "status": schema.StringAttribute{Computed: true}, "ip": schema.StringAttribute{Computed: true}, "created_at": schema.StringAttribute{Computed: true}, "expires_at": schema.StringAttribute{Computed: true}, "allow_destroy": schema.BoolAttribute{Optional: true, Computed: true, Description: "Must be true before Terraform may delete the paid service.", Default: booldefault.StaticBool(false)},
	}}
}
func (r *Service) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	r.client = req.ProviderData.(*aeza.Client)
}
func (r *Service) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var d ServiceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	params := map[string]any{}
	for k, v := range d.Parameters.Elements() {
		if s, ok := v.(types.String); ok {
			params[k] = s.ValueString()
		}
	}
	keys := []int64{}
	for _, v := range d.SSHKeyIDs.Elements() {
		if n, ok := v.(types.Int64); ok {
			keys = append(keys, n.ValueInt64())
		}
	}
	out, err := r.client.CreateService(ctx, d.PaymentMethod.ValueString(), aeza.OrderItem{ProductID: d.ProductID.ValueInt64(), Count: 1, Name: d.Name.ValueString(), Term: d.PaymentTerm.ValueString(), TermCount: int(d.TermCount.ValueInt64()), AutoProlong: d.AutoProlong.ValueBool(), Parameters: params, SSHKeyIDs: keys})
	if err != nil {
		resp.Diagnostics.AddError("Create Aeza service failed", err.Error())
		return
	}
	id := extractID(out)
	service, err := r.client.ResolveCreatedService(ctx, id, d.Name.ValueString(), 10*time.Minute)
	if err != nil {
		resp.Diagnostics.AddError("Create Aeza service did not reach a stable state", err.Error())
		return
	}
	d.ID = types.StringValue(strconv.FormatInt(service.ID, 10))
	if !r.readInto(ctx, &d, &resp.Diagnostics) {
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.AddError("Create Aeza service did not reach a stable state", "The service disappeared before Terraform could read it.")
		}
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, d)...)
}
func extractID(v map[string]any) int64 {
	for _, k := range []string{"id", "serviceId", "service_id"} {
		if n, ok := v[k].(float64); ok {
			return int64(n)
		}
	}
	if items, ok := v["items"].([]any); ok && len(items) > 0 {
		if m, ok := items[0].(map[string]any); ok {
			return extractID(m)
		}
	}
	return 0
}
func (r *Service) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var d ServiceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.readInto(ctx, &d, &resp.Diagnostics) {
		if !resp.Diagnostics.HasError() {
			resp.State.RemoveResource(ctx)
		}
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, d)...)
}
func (r *Service) readInto(ctx context.Context, d *ServiceModel, diags *diag.Diagnostics) bool {
	id, err := strconv.ParseInt(d.ID.ValueString(), 10, 64)
	if err != nil {
		diags.AddError("Invalid service id", err.Error())
		return false
	}
	s, err := r.client.GetService(ctx, id)
	if err != nil {
		if aeza.IsNotFound(err) {
			return false
		}
		diags.AddError("Read Aeza service failed", err.Error())
		return false
	}
	d.ID = types.StringValue(strconv.FormatInt(s.ID, 10))
	d.Name = types.StringValue(s.Name)
	d.ProductID = types.Int64Value(s.ProductID)
	d.Status = types.StringValue(s.Status)
	d.IP = types.StringValue(s.IP)
	d.AutoProlong = types.BoolValue(s.AutoProlong)
	d.CreatedAt = types.StringValue(s.CreatedAt)
	d.ExpiresAt = types.StringValue(s.ExpiresAt)
	return true
}
func (r *Service) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var d, old ServiceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &d)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var auto *bool
	if !d.AutoProlong.IsNull() && !d.AutoProlong.IsUnknown() {
		v := d.AutoProlong.ValueBool()
		auto = &v
	}
	id, _ := strconv.ParseInt(old.ID.ValueString(), 10, 64)
	if err := r.client.EditService(ctx, id, d.Name.ValueString(), auto); err != nil {
		resp.Diagnostics.AddError("Update Aeza service failed", err.Error())
		return
	}
	if !r.readInto(ctx, &d, &resp.Diagnostics) {
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.AddError("Update Aeza service failed", "The service disappeared before Terraform could read it.")
		}
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, d)...)
}
func (r *Service) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var d ServiceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, err := strconv.ParseInt(d.ID.ValueString(), 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid service id", err.Error())
		return
	}
	if !d.AllowDestroy.ValueBool() {
		resp.Diagnostics.AddError("Refusing to delete Aeza service", "Set allow_destroy = true explicitly before deleting a paid service.")
		return
	}
	if err := r.client.DeleteService(ctx, id); err != nil {
		if aeza.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Delete Aeza service failed", err.Error())
		return
	}
}
func (r *Service) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (r *Service) ModifyPlan(context.Context, resource.ModifyPlanRequest, *resource.ModifyPlanResponse) {
}

var _ resource.Resource = &Service{}
var _ resource.ResourceWithConfigure = &Service{}
var _ resource.ResourceWithImportState = &Service{}
var _ = fmt.Sprintf

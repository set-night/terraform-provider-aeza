package resources

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vpnmirror/terraform-provider-aeza/internal/aeza"
	"strconv"
	"strings"
)

type IPv4Model struct {
	ID            types.String `tfsdk:"id"`
	ServiceID     types.Int64  `tfsdk:"service_id"`
	Address       types.String `tfsdk:"address"`
	Gateway       types.String `tfsdk:"gateway"`
	Mask          types.String `tfsdk:"mask"`
	Domain        types.String `tfsdk:"domain"`
	PaymentMethod types.String `tfsdk:"payment_method"`
	MakeMain      types.Bool   `tfsdk:"make_main"`
	AllowDestroy  types.Bool   `tfsdk:"allow_destroy"`
}
type IPv4Resource struct{ client *aeza.Client }

func NewIPv4() resource.Resource { return &IPv4Resource{} }
func (r *IPv4Resource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ipv4"
}
func (r *IPv4Resource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Attaches one additional IPv4 address to an Aeza service. Purchase and deletion are billable operations.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true}, "service_id": schema.Int64Attribute{Required: true}, "address": schema.StringAttribute{Computed: true}, "gateway": schema.StringAttribute{Computed: true}, "mask": schema.StringAttribute{Computed: true}, "domain": schema.StringAttribute{Optional: true}, "payment_method": schema.StringAttribute{Optional: true, Computed: true, Description: "Payment method for the IPv4 purchase.", Default: stringdefault.StaticString("balance")}, "make_main": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)}, "allow_destroy": schema.BoolAttribute{Optional: true, Computed: true, Description: "Must be true before Terraform may delete the paid IPv4 allocation.", Default: booldefault.StaticBool(false)}}}
}
func (r *IPv4Resource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*aeza.Client)
	}
}
func (r *IPv4Resource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var d IPv4Model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	out, err := r.client.BuyIPv4(ctx, d.ServiceID.ValueInt64(), d.PaymentMethod.ValueString(), d.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Buy Aeza IPv4 failed", err.Error())
		return
	}
	if id, ok := out["externalId"].(string); ok {
		d.ID = types.StringValue(id)
	} else if id, ok := out["id"].(string); ok {
		d.ID = types.StringValue(id)
	} else {
		resp.Diagnostics.AddError("Buy Aeza IPv4 failed", "API response did not contain an IPv4 identifier")
		return
	}
	if !r.refresh(ctx, &d, &resp.Diagnostics) {
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.AddError("Buy Aeza IPv4 failed", "The allocated IPv4 was not visible in the service inventory.")
		}
		return
	}
	if d.MakeMain.ValueBool() {
		if err := r.client.MakeMainIPv4(ctx, d.ServiceID.ValueInt64(), d.ID.ValueString()); err != nil {
			resp.Diagnostics.AddError("Make Aeza IPv4 main failed", err.Error())
			return
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, d)...)
}
func (r *IPv4Resource) refresh(ctx context.Context, d *IPv4Model, diags *diag.Diagnostics) bool {
	list, err := r.client.ListIPv4(ctx, d.ServiceID.ValueInt64())
	if err != nil {
		diags.AddError("Read Aeza IPv4 failed", err.Error())
		return false
	}
	for _, ip := range list.Items {
		if ip.Key == d.ID.ValueString() || ip.Value == d.Address.ValueString() {
			d.ID = types.StringValue(ip.Key)
			d.Address = types.StringValue(ip.Value)
			d.Gateway = types.StringValue(ip.Gateway)
			d.Mask = types.StringValue(ip.Mask)
			if ip.Domain != "" {
				d.Domain = types.StringValue(ip.Domain)
			}
			return true
		}
	}
	return false
}
func (r *IPv4Resource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var d IPv4Model
	resp.Diagnostics.Append(req.State.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.refresh(ctx, &d, &resp.Diagnostics) {
		if !resp.Diagnostics.HasError() {
			resp.State.RemoveResource(ctx)
		}
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, d)...)
}
func (r *IPv4Resource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var d, old IPv4Model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &d)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !d.Domain.IsNull() && !d.Domain.IsUnknown() && d.Domain.ValueString() != old.Domain.ValueString() && d.Domain.ValueString() != "" {
		if err := r.client.EditPTR(ctx, d.ServiceID.ValueInt64(), d.ID.ValueString(), d.Domain.ValueString()); err != nil {
			resp.Diagnostics.AddError("Update Aeza IPv4 PTR failed", err.Error())
			return
		}
	}
	if d.MakeMain.ValueBool() && !old.MakeMain.ValueBool() {
		if err := r.client.MakeMainIPv4(ctx, d.ServiceID.ValueInt64(), d.ID.ValueString()); err != nil {
			resp.Diagnostics.AddError("Make Aeza IPv4 main failed", err.Error())
			return
		}
	}
	if !r.refresh(ctx, &d, &resp.Diagnostics) {
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.AddError("Update Aeza IPv4 failed", "The IPv4 allocation disappeared before Terraform could read it.")
		}
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, d)...)
}
func (r *IPv4Resource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var d IPv4Model
	resp.Diagnostics.Append(req.State.Get(ctx, &d)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !d.AllowDestroy.ValueBool() {
		resp.Diagnostics.AddError("Refusing to delete Aeza IPv4", "Set allow_destroy = true explicitly before deleting a paid IPv4 allocation.")
		return
	}
	if err := r.client.DeleteIPv4(ctx, d.ServiceID.ValueInt64(), d.ID.ValueString()); err != nil {
		if aeza.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Delete Aeza IPv4 failed", err.Error())
	}
}
func (r *IPv4Resource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "/", 2)
	if len(parts) != 2 {
		resp.Diagnostics.AddAttributeError(path.Root("id"), "Invalid Aeza IPv4 import ID", "Use the format <service_id>/<ipv4_key>, for example 123456/789.")
		return
	}
	serviceID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || serviceID <= 0 || parts[1] == "" {
		resp.Diagnostics.AddAttributeError(path.Root("id"), "Invalid Aeza IPv4 import ID", "The service ID must be a positive integer and the IPv4 key must be present.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("service_id"), serviceID)...)
}

var _ resource.Resource = &IPv4Resource{}
var _ resource.ResourceWithConfigure = &IPv4Resource{}
var _ resource.ResourceWithImportState = &IPv4Resource{}
var _ = strconv.IntSize

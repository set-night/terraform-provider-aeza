package datasources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vpnmirror/terraform-provider-aeza/internal/aeza"
)

type Services struct{ client *aeza.Client }

type ServicesModel struct {
	Services []ServiceModel `tfsdk:"services"`
}

type ServiceModel struct {
	ID          types.Int64  `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	ProductID   types.Int64  `tfsdk:"product_id"`
	Status      types.String `tfsdk:"status"`
	IP          types.String `tfsdk:"ip"`
	AutoProlong types.Bool   `tfsdk:"auto_prolong"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
	ExpiresAt   types.String `tfsdk:"expires_at"`
}

func NewServices() datasource.DataSource { return &Services{} }

func (d *Services) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_services"
}

func (d *Services) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists Aeza services visible to the configured API key.",
		Attributes: map[string]schema.Attribute{
			"services": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"id": schema.Int64Attribute{Computed: true}, "name": schema.StringAttribute{Computed: true}, "product_id": schema.Int64Attribute{Computed: true}, "status": schema.StringAttribute{Computed: true}, "ip": schema.StringAttribute{Computed: true}, "auto_prolong": schema.BoolAttribute{Computed: true}, "created_at": schema.StringAttribute{Computed: true}, "updated_at": schema.StringAttribute{Computed: true}, "expires_at": schema.StringAttribute{Computed: true},
				}},
			},
		},
	}
}

func (d *Services) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData != nil {
		d.client = req.ProviderData.(*aeza.Client)
	}
}

func (d *Services) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	services, err := d.client.ListServices(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Read Aeza services failed", err.Error())
		return
	}
	model := ServicesModel{Services: make([]ServiceModel, 0, len(services.Items))}
	for _, service := range services.Items {
		model.Services = append(model.Services, ServiceModel{ID: types.Int64Value(service.ID), Name: types.StringValue(service.Name), ProductID: types.Int64Value(service.ProductID), Status: types.StringValue(service.Status), IP: types.StringValue(service.IP), AutoProlong: types.BoolValue(service.AutoProlong), CreatedAt: types.StringValue(service.CreatedAt), UpdatedAt: types.StringValue(service.UpdatedAt), ExpiresAt: types.StringValue(service.ExpiresAt)})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

var _ datasource.DataSource = &Services{}
var _ datasource.DataSourceWithConfigure = &Services{}

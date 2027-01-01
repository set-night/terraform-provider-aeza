package provider

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/vpnmirror/terraform-provider-aeza/internal/aeza"
	"github.com/vpnmirror/terraform-provider-aeza/internal/datasources"
	"github.com/vpnmirror/terraform-provider-aeza/internal/resources"
	"os"
	"time"
)

type Provider struct{ version string }
type ProviderData struct{ Client *aeza.Client }

func New(version string) func() provider.Provider {
	return func() provider.Provider { return &Provider{version: version} }
}
func (p *Provider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "aeza"
	resp.Version = p.version
}
func (p *Provider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"base_url":        schema.StringAttribute{Optional: true, Description: "Aeza API base URL without /v2. Defaults to https://my.aeza.net/api."},
		"api_key":         schema.StringAttribute{Optional: true, Sensitive: true, Description: "Aeza API key. Prefer AEZA_API_KEY."},
		"request_timeout": schema.Int64Attribute{Optional: true, Description: "HTTP timeout in seconds."},
	}}
}
func (p *Provider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var c struct {
		BaseURL types.String `tfsdk:"base_url"`
		APIKey  types.String `tfsdk:"api_key"`
		Timeout types.Int64  `tfsdk:"request_timeout"`
	}
	resp.Diagnostics.Append(req.Config.Get(ctx, &c)...)
	if resp.Diagnostics.HasError() {
		return
	}
	key := c.APIKey.ValueString()
	if key == "" {
		key = os.Getenv("AEZA_API_KEY")
	}
	base := c.BaseURL.ValueString()
	if base == "" {
		base = "https://my.aeza.net/api"
	}
	to := c.Timeout.ValueInt64()
	if to <= 0 {
		to = 60
	}
	client, err := aeza.NewClient(base, key, time.Duration(to)*time.Second)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("api_key"), "Aeza provider configuration failed", err.Error())
		return
	}
	resp.DataSourceData = client
	resp.ResourceData = client
}
func (p *Provider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{resources.NewService, resources.NewServiceAction, resources.NewIPv4}
}
func (p *Provider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{datasources.NewServices}
}
func (p *Provider) ValidateConfig(ctx context.Context, req provider.ValidateConfigRequest, resp *provider.ValidateConfigResponse) {
}

var _ provider.Provider = &Provider{}
var _ diag.Diagnostics

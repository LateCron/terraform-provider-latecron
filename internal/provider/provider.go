package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure the provider satisfies the expected interfaces.
var (
	_ provider.Provider = &latecronProvider{}
)

// latecronProviderModel maps provider schema data to a Go type.
type latecronProviderModel struct {
	APIKey  types.String `tfsdk:"api_key"`
	BaseURL types.String `tfsdk:"base_url"`
}

// latecronProvider is the provider implementation.
type latecronProvider struct {
	version string
}

// New returns a factory function that creates a new provider instance.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &latecronProvider{
			version: version,
		}
	}
}

// Metadata returns the provider type name.
func (p *latecronProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "latecron"
	resp.Version = p.version
}

// Schema defines the provider-level schema.
func (p *latecronProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The LateCron provider lets you manage cron job monitors, scheduled monitors, and alert channels on [LateCron](https://latecron.dev).",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "API key for authenticating with the LateCron API. Can also be set via the `LATECRON_API_KEY` environment variable.",
			},
			"base_url": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Base URL of the LateCron API. Defaults to `https://latecron.dev`. Override for self-hosted or staging environments.",
			},
		},
	}
}

// Configure prepares the LateCron API client for data sources and resources.
func (p *latecronProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config latecronProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Resolve API key: config value takes precedence over env var.
	apiKey := os.Getenv("LATECRON_API_KEY")
	if !config.APIKey.IsNull() && !config.APIKey.IsUnknown() {
		apiKey = config.APIKey.ValueString()
	}

	if apiKey == "" {
		resp.Diagnostics.AddError(
			"Missing API Key",
			"The LateCron API key must be set in the provider configuration block (api_key) "+
				"or via the LATECRON_API_KEY environment variable.",
		)
		return
	}

	// Resolve base URL: config value takes precedence over default.
	baseURL := "https://latecron.dev"
	if !config.BaseURL.IsNull() && !config.BaseURL.IsUnknown() {
		baseURL = config.BaseURL.ValueString()
	}

	client := NewClient(baseURL, apiKey, p.version)

	resp.DataSourceData = client
	resp.ResourceData = client
}

// Resources defines the resources implemented in the provider.
func (p *latecronProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewMonitorResource,
		NewScheduledMonitorResource,
		NewAlertChannelResource,
	}
}

// DataSources defines the data sources implemented in the provider.
func (p *latecronProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewMonitorDataSource,
		NewMonitorsDataSource,
	}
}

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure interface compliance.
var _ datasource.DataSource = &monitorDataSource{}

// NewMonitorDataSource returns a new data source instance for looking up a single monitor.
func NewMonitorDataSource() datasource.DataSource {
	return &monitorDataSource{}
}

// monitorDataSource implements the latecron_monitor data source.
type monitorDataSource struct {
	client *Client
}

// monitorDataSourceModel maps the data source schema to a Go struct.
type monitorDataSourceModel struct {
	ID           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	Slug         types.String `tfsdk:"slug"`
	Type         types.String `tfsdk:"type"`
	Interval     types.String `tfsdk:"interval"`
	GracePeriod  types.Int64  `tfsdk:"grace_period"`
	Status       types.String `tfsdk:"status"`
	PingURL      types.String `tfsdk:"ping_url"`
	Paused       types.Bool   `tfsdk:"paused"`
	Tags         types.List   `tfsdk:"tags"`
	TargetURL    types.String `tfsdk:"target_url"`
	TargetMethod types.String `tfsdk:"target_method"`
	RetryEnabled types.Bool   `tfsdk:"retry_enabled"`
	CreatedAt    types.String `tfsdk:"created_at"`
	UpdatedAt    types.String `tfsdk:"updated_at"`
}

// Metadata sets the data source type name.
func (d *monitorDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor"
}

// Schema defines the data source attributes.
func (d *monitorDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Look up a single LateCron monitor by its `id` or `name`. At least one of the two must be provided. When both are set, `id` takes precedence.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The UUID of the monitor to look up.",
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The name of the monitor to look up. Returns the first match.",
			},
			"slug": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "URL-safe slug for the monitor.",
			},
			"type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The monitor type: `passive` (ping-based) or `scheduled` (active HTTP check).",
			},
			"interval": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "How often the monitor expects activity. Human-readable value such as `5m`, `1h`, or `1d`.",
			},
			"grace_period": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Grace period in minutes before a missed check triggers an alert.",
			},
			"status": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Current monitor status: `new`, `up`, `down`, or `paused`.",
			},
			"ping_url": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The URL to ping when the job completes. Only set for passive monitors.",
			},
			"paused": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the monitor is currently paused.",
			},
			"tags": schema.ListAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Tags attached to the monitor.",
			},
			"target_url": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The URL called on each scheduled execution. Only set for scheduled monitors.",
			},
			"target_method": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "HTTP method used for scheduled monitor requests (e.g. `GET`, `POST`).",
			},
			"retry_enabled": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether failed scheduled executions are automatically retried.",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Timestamp when the monitor was created.",
			},
			"updated_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Timestamp when the monitor was last updated.",
			},
		},
	}
}

// Configure stores the provider-configured client.
func (d *monitorDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = client
}

// Read fetches a single monitor by ID or name and maps it to the data source state.
func (d *monitorDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config monitorDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	idProvided := !config.ID.IsNull() && !config.ID.IsUnknown()
	nameProvided := !config.Name.IsNull() && !config.Name.IsUnknown()

	if !idProvided && !nameProvided {
		resp.Diagnostics.AddError(
			"Missing Required Attribute",
			"At least one of `id` or `name` must be provided to look up a monitor.",
		)
		return
	}

	var monitor *Monitor

	if idProvided {
		// Look up by ID.
		m, err := d.client.GetMonitor(ctx, config.ID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Monitor", err.Error())
			return
		}
		if m == nil {
			resp.Diagnostics.AddError(
				"Monitor Not Found",
				fmt.Sprintf("No monitor found with id %q.", config.ID.ValueString()),
			)
			return
		}
		monitor = m
	} else {
		// Look up by name — list all and find first match.
		monitors, err := d.client.ListMonitors(ctx, "")
		if err != nil {
			resp.Diagnostics.AddError("Error Listing Monitors", err.Error())
			return
		}

		target := config.Name.ValueString()
		for i := range monitors {
			if monitors[i].Name == target {
				monitor = &monitors[i]
				break
			}
		}

		if monitor == nil {
			resp.Diagnostics.AddError(
				"Monitor Not Found",
				fmt.Sprintf("No monitor found with name %q.", target),
			)
			return
		}
	}

	// Map API response to state.
	d.mapMonitorToState(ctx, monitor, &config, resp)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// mapMonitorToState converts an API Monitor into the data source model.
func (d *monitorDataSource) mapMonitorToState(ctx context.Context, m *Monitor, state *monitorDataSourceModel, resp *datasource.ReadResponse) {
	state.ID = types.StringValue(m.ID)
	state.Name = types.StringValue(m.Name)
	state.Slug = types.StringValue(m.Slug)
	state.Type = types.StringValue(m.Type)
	state.Status = types.StringValue(m.Status)
	state.Paused = types.BoolValue(m.Status == "paused")
	state.RetryEnabled = types.BoolValue(m.RetryEnabled)
	state.TargetMethod = types.StringValue(m.TargetMethod)
	state.CreatedAt = types.StringValue(m.CreatedAt)
	state.UpdatedAt = types.StringValue(m.UpdatedAt)

	// Convert interval_seconds to human-readable string.
	interval, err := SecondsToInterval(m.IntervalSeconds)
	if err != nil {
		resp.Diagnostics.AddError("Error Converting Interval", fmt.Sprintf("Could not convert %d seconds to interval: %s", m.IntervalSeconds, err))
		return
	}
	state.Interval = types.StringValue(interval)

	// Convert grace_seconds to minutes.
	state.GracePeriod = types.Int64Value(int64(m.GraceSeconds / 60))

	// Construct ping_url for passive monitors.
	if m.Type == "passive" {
		state.PingURL = types.StringValue(fmt.Sprintf("%s/cron/%s/ping", d.client.BaseURL, m.Slug))
	} else {
		state.PingURL = types.StringValue("")
	}

	// Target URL.
	if m.TargetURL != nil {
		state.TargetURL = types.StringValue(*m.TargetURL)
	} else {
		state.TargetURL = types.StringValue("")
	}

	// Tags.
	if len(m.Tags) > 0 {
		tagList, diags := types.ListValueFrom(ctx, types.StringType, m.Tags)
		resp.Diagnostics.Append(diags...)
		state.Tags = tagList
	} else {
		state.Tags = types.ListValueMust(types.StringType, []attr.Value{})
	}
}

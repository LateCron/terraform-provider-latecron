package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure interface compliance.
var _ datasource.DataSource = &monitorsDataSource{}

// NewMonitorsDataSource returns a new data source instance for listing monitors.
func NewMonitorsDataSource() datasource.DataSource {
	return &monitorsDataSource{}
}

// monitorsDataSource implements the latecron_monitors data source.
type monitorsDataSource struct {
	client *Client
}

// monitorsDataSourceModel maps the data source schema to a Go struct.
type monitorsDataSourceModel struct {
	Status   types.String `tfsdk:"status"`
	Monitors types.List   `tfsdk:"monitors"`
}

// monitorListItemModel represents a single monitor in the list output.
type monitorListItemModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Slug        types.String `tfsdk:"slug"`
	Type        types.String `tfsdk:"type"`
	Interval    types.String `tfsdk:"interval"`
	GracePeriod types.Int64  `tfsdk:"grace_period"`
	Status      types.String `tfsdk:"status"`
	Paused      types.Bool   `tfsdk:"paused"`
	PingURL     types.String `tfsdk:"ping_url"`
	Tags        types.List   `tfsdk:"tags"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

// monitorListItemAttrTypes returns the attribute type map for the nested monitor object.
func monitorListItemAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":           types.StringType,
		"name":         types.StringType,
		"slug":         types.StringType,
		"type":         types.StringType,
		"interval":     types.StringType,
		"grace_period": types.Int64Type,
		"status":       types.StringType,
		"paused":       types.BoolType,
		"ping_url":     types.StringType,
		"tags":         types.ListType{ElemType: types.StringType},
		"created_at":   types.StringType,
		"updated_at":   types.StringType,
	}
}

// Metadata sets the data source type name.
func (d *monitorsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitors"
}

// monitorObjectSchema returns the nested schema for a single monitor in the list.
func monitorObjectSchema() schema.NestedAttributeObject {
	return schema.NestedAttributeObject{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The unique identifier of the monitor.",
			},
			"name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The name of the monitor.",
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
			"paused": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the monitor is currently paused.",
			},
			"ping_url": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The URL to ping when the job completes. Only set for passive monitors.",
			},
			"tags": schema.ListAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Tags attached to the monitor.",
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

// Schema defines the data source attributes.
func (d *monitorsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists all LateCron monitors, optionally filtered by status.",
		Attributes: map[string]schema.Attribute{
			"status": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Filter monitors by status. Valid values: `new`, `up`, `down`, `paused`.",
				Validators: []validator.String{
					stringvalidator.OneOf("new", "up", "down", "paused"),
				},
			},
			"monitors": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "The list of monitors matching the filter criteria.",
				NestedObject:        monitorObjectSchema(),
			},
		},
	}
}

// Configure stores the provider-configured client.
func (d *monitorsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

// Read fetches all monitors and maps them to the data source state.
func (d *monitorsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config monitorsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Determine optional status filter.
	statusFilter := ""
	if !config.Status.IsNull() && !config.Status.IsUnknown() {
		statusFilter = config.Status.ValueString()
	}

	monitors, err := d.client.ListMonitors(ctx, statusFilter)
	if err != nil {
		resp.Diagnostics.AddError("Error Listing Monitors", err.Error())
		return
	}

	// Convert each API monitor into an object value.
	monitorObjects := make([]attr.Value, 0, len(monitors))
	for _, m := range monitors {
		interval, err := SecondsToInterval(m.IntervalSeconds)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error Converting Interval",
				fmt.Sprintf("Could not convert %d seconds for monitor %q: %s", m.IntervalSeconds, m.Name, err),
			)
			return
		}

		graceMinutes := int64(m.GraceSeconds / 60)

		pingURL := ""
		if m.Type == "passive" {
			pingURL = fmt.Sprintf("%s/cron/%s/ping", d.client.BaseURL, m.Slug)
		}

		// Build tags list value.
		var tagsList types.List
		if len(m.Tags) > 0 {
			tl, diags := types.ListValueFrom(ctx, types.StringType, m.Tags)
			resp.Diagnostics.Append(diags...)
			if resp.Diagnostics.HasError() {
				return
			}
			tagsList = tl
		} else {
			tagsList = types.ListValueMust(types.StringType, []attr.Value{})
		}

		obj, diags := types.ObjectValue(monitorListItemAttrTypes(), map[string]attr.Value{
			"id":           types.StringValue(m.ID),
			"name":         types.StringValue(m.Name),
			"slug":         types.StringValue(m.Slug),
			"type":         types.StringValue(m.Type),
			"interval":     types.StringValue(interval),
			"grace_period": types.Int64Value(graceMinutes),
			"status":       types.StringValue(m.Status),
			"paused":       types.BoolValue(m.Status == "paused"),
			"ping_url":     types.StringValue(pingURL),
			"tags":         tagsList,
			"created_at":   types.StringValue(m.CreatedAt),
			"updated_at":   types.StringValue(m.UpdatedAt),
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		monitorObjects = append(monitorObjects, obj)
	}

	monitorsList, diags := types.ListValue(
		types.ObjectType{AttrTypes: monitorListItemAttrTypes()},
		monitorObjects,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	config.Monitors = monitorsList

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure interface compliance.
var (
	_ resource.Resource                = &monitorResource{}
	_ resource.ResourceWithImportState = &monitorResource{}
)

// NewMonitorResource returns a new monitor resource instance.
func NewMonitorResource() resource.Resource {
	return &monitorResource{}
}

// monitorResource implements the latecron_monitor resource.
type monitorResource struct {
	client *Client
}

// monitorResourceModel maps the resource schema to a Go struct.
type monitorResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Interval    types.String `tfsdk:"interval"`
	GracePeriod types.Int64  `tfsdk:"grace_period"`
	Paused      types.Bool   `tfsdk:"paused"`
	Tags        types.List   `tfsdk:"tags"`
	Slug        types.String `tfsdk:"slug"`
	PingURL     types.String `tfsdk:"ping_url"`
	Status      types.String `tfsdk:"status"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

// Metadata sets the resource type name.
func (r *monitorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor"
}

// Schema defines the resource attributes.
func (r *monitorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a passive (ping-based) monitor on LateCron. The monitor expects to receive a ping at its `ping_url` within each interval window.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The unique identifier of the monitor.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The name of the monitor. Changing this updates the monitor in place.",
			},
			"interval": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "How often the job is expected to run. Valid values: `1m`, `2m`, `5m`, `10m`, `15m`, `30m`, `1h`, `2h`, `6h`, `12h`, `1d`, `1w`.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						"1m", "2m", "5m", "10m", "15m", "30m",
						"1h", "2h", "6h", "12h", "1d", "1w",
					),
				},
			},
			"grace_period": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
				MarkdownDescription: "Grace period in minutes before a missed ping triggers an alert.",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"paused": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Whether the monitor is paused.",
			},
			"tags": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Tags for the monitor.",
			},
			"slug": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "URL-safe slug for the monitor.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ping_url": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The URL to ping when the job completes.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"status": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Current monitor status: `new`, `up`, `down`, `fail`, or `paused`.",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Timestamp when the monitor was created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Timestamp when the monitor was last updated.",
			},
		},
	}
}

// Configure stores the provider-configured client for resource operations.
func (r *monitorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

// Create creates a new passive monitor.
func (r *monitorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan monitorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	intervalSeconds, err := IntervalToSeconds(plan.Interval.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid Interval", err.Error())
		return
	}

	graceSeconds := int(plan.GracePeriod.ValueInt64()) * 60

	var tags []string
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		resp.Diagnostics.Append(plan.Tags.ElementsAs(ctx, &tags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	input := CreateMonitorInput{
		Name:            plan.Name.ValueString(),
		Type:            "passive",
		IntervalSeconds: intervalSeconds,
		GraceSeconds:    graceSeconds,
		Tags:            tags,
	}

	monitor, pingURL, err := r.client.CreateMonitor(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Monitor", err.Error())
		return
	}

	plan.ID = types.StringValue(monitor.ID)
	plan.Slug = types.StringValue(monitor.Slug)
	plan.PingURL = types.StringValue(pingURL)
	plan.Status = types.StringValue(monitor.Status)
	plan.CreatedAt = types.StringValue(monitor.CreatedAt)
	plan.UpdatedAt = types.StringValue(monitor.UpdatedAt)

	// If the user wants the monitor paused, pause it after creation.
	if plan.Paused.ValueBool() {
		pausedMonitor, err := r.client.PauseMonitor(ctx, monitor.ID)
		if err != nil {
			resp.Diagnostics.AddError("Error Pausing Monitor", err.Error())
			return
		}
		plan.Status = types.StringValue(pausedMonitor.Status)
		plan.UpdatedAt = types.StringValue(pausedMonitor.UpdatedAt)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Read refreshes the resource state from the API.
func (r *monitorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state monitorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	monitor, err := r.client.GetMonitor(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Monitor", err.Error())
		return
	}

	// If the monitor was deleted out-of-band, remove it from state.
	if monitor == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	interval, err := SecondsToInterval(monitor.IntervalSeconds)
	if err != nil {
		resp.Diagnostics.AddError("Error Converting Interval", err.Error())
		return
	}

	graceMinutes := int64(monitor.GraceSeconds / 60)
	pingURL := fmt.Sprintf("%s/cron/%s/ping", r.client.BaseURL, monitor.Slug)

	state.ID = types.StringValue(monitor.ID)
	state.Name = types.StringValue(monitor.Name)
	state.Interval = types.StringValue(interval)
	state.GracePeriod = types.Int64Value(graceMinutes)
	state.Paused = types.BoolValue(monitor.Status == "paused")
	state.Slug = types.StringValue(monitor.Slug)
	state.PingURL = types.StringValue(pingURL)
	state.Status = types.StringValue(monitor.Status)
	state.CreatedAt = types.StringValue(monitor.CreatedAt)
	state.UpdatedAt = types.StringValue(monitor.UpdatedAt)

	// Map tags — preserve null if the API returns an empty slice and the user
	// never set tags (avoids unnecessary diff).
	if len(monitor.Tags) > 0 {
		tagList, diags := types.ListValueFrom(ctx, types.StringType, monitor.Tags)
		resp.Diagnostics.Append(diags...)
		state.Tags = tagList
	} else if state.Tags.IsNull() {
		// Keep null to avoid plan diff when user omits tags.
		state.Tags = types.ListNull(types.StringType)
	} else {
		state.Tags = types.ListNull(types.StringType)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update modifies an existing monitor.
func (r *monitorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan monitorResourceModel
	var state monitorResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Build the update input with only changed fields.
	input := UpdateMonitorInput{}

	if !plan.Name.Equal(state.Name) {
		v := plan.Name.ValueString()
		input.Name = &v
	}

	if !plan.Interval.Equal(state.Interval) {
		seconds, err := IntervalToSeconds(plan.Interval.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Invalid Interval", err.Error())
			return
		}
		input.IntervalSeconds = &seconds
	}

	if !plan.GracePeriod.Equal(state.GracePeriod) {
		seconds := int(plan.GracePeriod.ValueInt64()) * 60
		input.GraceSeconds = &seconds
	}

	monitor, err := r.client.UpdateMonitor(ctx, state.ID.ValueString(), input)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Monitor", err.Error())
		return
	}

	// Handle pause toggling: compare planned paused value against current state.
	planPaused := plan.Paused.ValueBool()
	statePaused := state.Paused.ValueBool()

	if planPaused != statePaused {
		if planPaused {
			pausedMonitor, err := r.client.PauseMonitor(ctx, monitor.ID)
			if err != nil {
				resp.Diagnostics.AddError("Error Pausing Monitor", err.Error())
				return
			}
			monitor = pausedMonitor
		} else {
			resumedMonitor, err := r.client.ResumeMonitor(ctx, monitor.ID)
			if err != nil {
				resp.Diagnostics.AddError("Error Resuming Monitor", err.Error())
				return
			}
			monitor = resumedMonitor
		}
	}

	// Handle tags update via a separate PATCH if tags changed.
	if !plan.Tags.Equal(state.Tags) {
		var tags []string
		if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
			resp.Diagnostics.Append(plan.Tags.ElementsAs(ctx, &tags, false)...)
			if resp.Diagnostics.HasError() {
				return
			}
		}
		// Tags are updated by sending a full replacement via the API.
		// The UpdateMonitorInput doesn't have tags, so we re-create with
		// current settings. For now, use a direct API call.
		tagPayload := struct {
			Tags []string `json:"tags"`
		}{Tags: tags}

		tagReq, err := r.client.newRequest(ctx, "PATCH", "/api/crons/"+monitor.ID, tagPayload)
		if err != nil {
			resp.Diagnostics.AddError("Error Updating Monitor Tags", err.Error())
			return
		}
		tagResp, err := r.client.doRequest(tagReq)
		if err != nil {
			resp.Diagnostics.AddError("Error Updating Monitor Tags", err.Error())
			return
		}
		body, err := readBody(tagResp)
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Tags Response", err.Error())
			return
		}
		if err := checkError(tagResp, body); err != nil {
			resp.Diagnostics.AddError("Error Updating Monitor Tags", err.Error())
			return
		}

		// Re-read the monitor to get the final state.
		monitor, err = r.client.GetMonitor(ctx, state.ID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Monitor After Tag Update", err.Error())
			return
		}
		if monitor == nil {
			resp.Diagnostics.AddError("Monitor not found", "The monitor was deleted externally during update.")
			return
		}
	}

	interval, err := SecondsToInterval(monitor.IntervalSeconds)
	if err != nil {
		resp.Diagnostics.AddError("Error Converting Interval", err.Error())
		return
	}

	graceMinutes := int64(monitor.GraceSeconds / 60)
	pingURL := fmt.Sprintf("%s/cron/%s/ping", r.client.BaseURL, monitor.Slug)

	plan.ID = types.StringValue(monitor.ID)
	plan.Slug = types.StringValue(monitor.Slug)
	plan.PingURL = types.StringValue(pingURL)
	plan.Status = types.StringValue(monitor.Status)
	plan.Paused = types.BoolValue(monitor.Status == "paused")
	plan.Interval = types.StringValue(interval)
	plan.GracePeriod = types.Int64Value(graceMinutes)
	plan.Name = types.StringValue(monitor.Name)
	plan.CreatedAt = types.StringValue(monitor.CreatedAt)
	plan.UpdatedAt = types.StringValue(monitor.UpdatedAt)

	if len(monitor.Tags) > 0 {
		tagList, diags := types.ListValueFrom(ctx, types.StringType, monitor.Tags)
		resp.Diagnostics.Append(diags...)
		plan.Tags = tagList
	} else if plan.Tags.IsNull() {
		plan.Tags = types.ListNull(types.StringType)
	} else {
		plan.Tags = types.ListNull(types.StringType)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete removes the monitor.
func (r *monitorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state monitorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteMonitor(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Deleting Monitor", err.Error())
	}
}

// ImportState allows importing an existing monitor by ID.
func (r *monitorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

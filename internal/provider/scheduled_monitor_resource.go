package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure interface compliance.
var (
	_ resource.Resource                = &scheduledMonitorResource{}
	_ resource.ResourceWithImportState = &scheduledMonitorResource{}
)

// NewScheduledMonitorResource returns a new scheduled monitor resource.
func NewScheduledMonitorResource() resource.Resource {
	return &scheduledMonitorResource{}
}

// scheduledMonitorResource implements the latecron_scheduled_monitor resource.
type scheduledMonitorResource struct {
	client *Client
}

// scheduledMonitorResourceModel describes the resource data model.
type scheduledMonitorResourceModel struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	Interval      types.String `tfsdk:"interval"`
	GracePeriod   types.Int64  `tfsdk:"grace_period"`
	TargetURL     types.String `tfsdk:"target_url"`
	TargetMethod  types.String `tfsdk:"target_method"`
	TargetHeaders types.Map    `tfsdk:"target_headers"`
	TargetBody    types.String `tfsdk:"target_body"`
	RetryEnabled  types.Bool   `tfsdk:"retry_enabled"`
	Paused        types.Bool   `tfsdk:"paused"`
	Tags          types.List   `tfsdk:"tags"`
	Slug          types.String `tfsdk:"slug"`
	Status        types.String `tfsdk:"status"`
	CreatedAt     types.String `tfsdk:"created_at"`
	UpdatedAt     types.String `tfsdk:"updated_at"`
}

// Metadata sets the resource type name.
func (r *scheduledMonitorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scheduled_monitor"
}

// Schema defines the resource schema.
func (r *scheduledMonitorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a LateCron **scheduled** monitor. Scheduled monitors actively call a target URL on a defined interval and alert when the request fails.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Unique identifier for the monitor.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The name of the scheduled monitor.",
			},
			"interval": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "How often to call the target URL. Valid values: `1m`, `2m`, `5m`, `10m`, `15m`, `30m`, `1h`, `2h`, `6h`, `12h`, `1d`, `1w`.",
				Validators: []validator.String{
					stringvalidator.OneOf("1m", "2m", "5m", "10m", "15m", "30m", "1h", "2h", "6h", "12h", "1d", "1w"),
				},
			},
			"grace_period": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
				MarkdownDescription: "Grace period in minutes before a failed execution triggers an alert.",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"target_url": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The URL to call on each scheduled execution. Must be publicly reachable.",
			},
			"target_method": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("GET"),
				MarkdownDescription: "HTTP method for the request. Valid values: `GET`, `POST`.",
				Validators: []validator.String{
					stringvalidator.OneOf("GET", "POST"),
				},
			},
			"target_headers": schema.MapAttribute{
				Optional:            true,
				Sensitive:           true,
				ElementType:         types.StringType,
				MarkdownDescription: "HTTP headers to include in the request. May contain authentication tokens.",
			},
			"target_body": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "Request body for POST requests. Ignored for GET requests.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"retry_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether to retry failed executions. Retries up to 3 times with increasing delays (~10s, ~2min, ~30min).",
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
				MarkdownDescription: "URL-friendly slug derived from the monitor name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"status": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Current status of the monitor (e.g. `up`, `down`, `paused`, `pending`).",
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

// Configure stores the provider-configured client for use in CRUD methods.
func (r *scheduledMonitorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// Create creates a new scheduled monitor.
func (r *scheduledMonitorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan scheduledMonitorResourceModel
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

	targetURL := plan.TargetURL.ValueString()
	input := CreateMonitorInput{
		Name:            plan.Name.ValueString(),
		Type:            "scheduled",
		IntervalSeconds: intervalSeconds,
		GraceSeconds:    graceSeconds,
		TargetURL:       &targetURL,
		TargetMethod:    plan.TargetMethod.ValueString(),
		RetryEnabled:    boolPtr(plan.RetryEnabled.ValueBool()),
	}

	// Set target headers if provided.
	if !plan.TargetHeaders.IsNull() && !plan.TargetHeaders.IsUnknown() {
		headers := make(map[string]string)
		resp.Diagnostics.Append(plan.TargetHeaders.ElementsAs(ctx, &headers, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		input.TargetHeaders = headers
	}

	// Set target body if provided.
	if !plan.TargetBody.IsNull() && !plan.TargetBody.IsUnknown() {
		body := plan.TargetBody.ValueString()
		input.TargetBody = &body
	}

	// Set tags if provided.
	if !plan.Tags.IsNull() && !plan.Tags.IsUnknown() {
		var tags []string
		resp.Diagnostics.Append(plan.Tags.ElementsAs(ctx, &tags, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		input.Tags = tags
	}

	tflog.Debug(ctx, "Creating scheduled monitor", map[string]interface{}{
		"name": plan.Name.ValueString(),
	})

	monitor, _, err := r.client.CreateMonitor(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Scheduled Monitor", err.Error())
		return
	}

	// If the monitor should be paused, pause it after creation.
	if plan.Paused.ValueBool() {
		monitor, err = r.client.PauseMonitor(ctx, monitor.ID)
		if err != nil {
			resp.Diagnostics.AddError("Error Pausing Scheduled Monitor", err.Error())
			return
		}
	}

	// Map response to state, preserving planned sensitive values.
	r.mapMonitorToState(ctx, monitor, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Read refreshes the Terraform state with the latest data from the API.
func (r *scheduledMonitorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state scheduledMonitorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	monitor, err := r.client.GetMonitor(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Scheduled Monitor", err.Error())
		return
	}

	// If the monitor was deleted outside Terraform, remove it from state.
	if monitor == nil {
		tflog.Warn(ctx, "Scheduled monitor not found, removing from state", map[string]interface{}{
			"id": state.ID.ValueString(),
		})
		resp.State.RemoveResource(ctx)
		return
	}

	// Preserve sensitive fields from existing state since the API returns masked values.
	existingHeaders := state.TargetHeaders
	existingBody := state.TargetBody

	r.mapMonitorToState(ctx, monitor, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Ensure sensitive fields are properly null-typed when empty (e.g. on import
	// where prior state has zero-value types.Map{} / types.String{}).
	if state.TargetHeaders.IsNull() || state.TargetHeaders.IsUnknown() || len(state.TargetHeaders.Elements()) == 0 {
		state.TargetHeaders = types.MapNull(types.StringType)
	}
	if state.TargetBody.IsNull() || state.TargetBody.IsUnknown() || state.TargetBody.ValueString() == "" {
		state.TargetBody = types.StringNull()
	}

	// Restore sensitive fields that the API masks.
	if !existingHeaders.IsNull() && !existingHeaders.IsUnknown() {
		state.TargetHeaders = existingHeaders
	}
	if !existingBody.IsNull() && !existingBody.IsUnknown() {
		state.TargetBody = existingBody
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Update modifies an existing scheduled monitor.
func (r *scheduledMonitorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan scheduledMonitorResourceModel
	var state scheduledMonitorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()

	intervalSeconds, err := IntervalToSeconds(plan.Interval.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid Interval", err.Error())
		return
	}

	graceSeconds := int(plan.GracePeriod.ValueInt64()) * 60

	name := plan.Name.ValueString()
	targetURL := plan.TargetURL.ValueString()
	targetMethod := plan.TargetMethod.ValueString()
	retryEnabled := plan.RetryEnabled.ValueBool()

	input := UpdateMonitorInput{
		Name:            &name,
		IntervalSeconds: &intervalSeconds,
		GraceSeconds:    &graceSeconds,
		TargetURL:       &targetURL,
		TargetMethod:    &targetMethod,
		RetryEnabled:    &retryEnabled,
	}

	// Set target headers if provided.
	if !plan.TargetHeaders.IsNull() && !plan.TargetHeaders.IsUnknown() {
		headers := make(map[string]string)
		resp.Diagnostics.Append(plan.TargetHeaders.ElementsAs(ctx, &headers, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		input.TargetHeaders = headers
	}

	// Set target body if provided.
	if !plan.TargetBody.IsNull() && !plan.TargetBody.IsUnknown() {
		body := plan.TargetBody.ValueString()
		input.TargetBody = &body
	}

	tflog.Debug(ctx, "Updating scheduled monitor", map[string]interface{}{
		"id": id,
	})

	monitor, err := r.client.UpdateMonitor(ctx, id, input)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Scheduled Monitor", err.Error())
		return
	}

	// Handle pause state changes.
	wasPaused := state.Paused.ValueBool()
	wantPaused := plan.Paused.ValueBool()

	if wantPaused && !wasPaused {
		monitor, err = r.client.PauseMonitor(ctx, id)
		if err != nil {
			resp.Diagnostics.AddError("Error Pausing Scheduled Monitor", err.Error())
			return
		}
	} else if !wantPaused && wasPaused {
		monitor, err = r.client.ResumeMonitor(ctx, id)
		if err != nil {
			resp.Diagnostics.AddError("Error Resuming Scheduled Monitor", err.Error())
			return
		}
	}

	// Map API response to state.
	r.mapMonitorToState(ctx, monitor, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// Preserve planned sensitive values — the API returns masked data.
	var plannedHeaders types.Map
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("target_headers"), &plannedHeaders)...)
	if !plannedHeaders.IsNull() {
		plan.TargetHeaders = plannedHeaders
	}

	var plannedBody types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("target_body"), &plannedBody)...)
	if !plannedBody.IsNull() {
		plan.TargetBody = plannedBody
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Delete removes the scheduled monitor.
func (r *scheduledMonitorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state scheduledMonitorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()

	tflog.Debug(ctx, "Deleting scheduled monitor", map[string]interface{}{
		"id": id,
	})

	err := r.client.DeleteMonitor(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("Error Deleting Scheduled Monitor", err.Error())
		return
	}
}

// ImportState handles terraform import by setting the resource ID.
func (r *scheduledMonitorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// mapMonitorToState maps the API Monitor response into the Terraform state model.
// Sensitive fields (target_headers, target_body) are NOT set here because the API
// returns masked values. Callers must preserve those from the plan or existing state.
func (r *scheduledMonitorResource) mapMonitorToState(_ context.Context, monitor *Monitor, model *scheduledMonitorResourceModel, diags *diag.Diagnostics) {
	model.ID = types.StringValue(monitor.ID)
	model.Name = types.StringValue(monitor.Name)
	model.Slug = types.StringValue(monitor.Slug)
	model.Status = types.StringValue(monitor.Status)
	model.CreatedAt = types.StringValue(monitor.CreatedAt)
	model.UpdatedAt = types.StringValue(monitor.UpdatedAt)

	// Convert interval seconds back to human-readable format.
	interval, err := SecondsToInterval(monitor.IntervalSeconds)
	if err != nil {
		diags.AddError("Error Mapping Interval", fmt.Sprintf("Could not convert %d seconds to interval: %s", monitor.IntervalSeconds, err))
		return
	}
	model.Interval = types.StringValue(interval)

	// Convert grace seconds back to minutes.
	model.GracePeriod = types.Int64Value(int64(monitor.GraceSeconds / 60))

	// Target URL.
	if monitor.TargetURL != nil {
		model.TargetURL = types.StringValue(*monitor.TargetURL)
	}

	// Target method.
	model.TargetMethod = types.StringValue(monitor.TargetMethod)

	// Retry enabled.
	model.RetryEnabled = types.BoolValue(monitor.RetryEnabled)

	// Paused: derive from status.
	model.Paused = types.BoolValue(monitor.Status == "paused")

	// Tags.
	if len(monitor.Tags) > 0 {
		tagValues := make([]attr.Value, len(monitor.Tags))
		for i, t := range monitor.Tags {
			tagValues[i] = types.StringValue(t)
		}
		tagsList, tagsDiags := types.ListValue(types.StringType, tagValues)
		diags.Append(tagsDiags...)
		model.Tags = tagsList
	} else if model.Tags.IsNull() {
		// Keep null if it was null before (user didn't specify tags).
		model.Tags = types.ListNull(types.StringType)
	} else {
		// User specified tags but they're now empty on the server.
		model.Tags = types.ListValueMust(types.StringType, []attr.Value{})
	}
}

// boolPtr returns a pointer to the given bool value.
func boolPtr(b bool) *bool {
	return &b
}

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure interface compliance.
var (
	_ resource.Resource                = &alertChannelResource{}
	_ resource.ResourceWithImportState = &alertChannelResource{}
)

// NewAlertChannelResource returns a new alert channel resource instance.
func NewAlertChannelResource() resource.Resource {
	return &alertChannelResource{}
}

// alertChannelResource implements the latecron_alert_channel resource.
type alertChannelResource struct {
	client *Client
}

// alertChannelResourceModel maps the resource schema to a Go struct.
type alertChannelResourceModel struct {
	ID        types.String `tfsdk:"id"`
	Type      types.String `tfsdk:"type"`
	Enabled   types.Bool   `tfsdk:"enabled"`
	Webhook   types.List   `tfsdk:"webhook"`
	Slack     types.List   `tfsdk:"slack"`
	PagerDuty types.List   `tfsdk:"pagerduty"`
	SMS       types.List   `tfsdk:"sms"`
	CreatedAt types.String `tfsdk:"created_at"`
}

// webhookModel maps the webhook nested block.
type webhookModel struct {
	URL     types.String `tfsdk:"url"`
	Headers types.Map    `tfsdk:"headers"`
}

// slackModel maps the slack nested block.
type slackModel struct {
	WebhookURL types.String `tfsdk:"webhook_url"`
}

// pagerdutyModel maps the pagerduty nested block.
type pagerdutyModel struct {
	RoutingKey types.String `tfsdk:"routing_key"`
}

// smsModel maps the sms nested block.
type smsModel struct {
	PhoneNumber types.String `tfsdk:"phone_number"`
}

// Object type definitions for nested blocks.
var (
	webhookAttrTypes = map[string]attr.Type{
		"url": types.StringType,
		"headers": types.MapType{
			ElemType: types.StringType,
		},
	}
	slackAttrTypes = map[string]attr.Type{
		"webhook_url": types.StringType,
	}
	pagerdutyAttrTypes = map[string]attr.Type{
		"routing_key": types.StringType,
	}
	smsAttrTypes = map[string]attr.Type{
		"phone_number": types.StringType,
	}
)

// Metadata sets the resource type name.
func (r *alertChannelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_alert_channel"
}

// Schema defines the resource attributes.
func (r *alertChannelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an alert channel on LateCron. Alert channels define where notifications are sent when a monitor changes state.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The unique identifier of the alert channel.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The type of alert channel. Valid values: webhook, slack, pagerduty, sms.",
				Validators: []validator.String{
					stringvalidator.OneOf("webhook", "slack", "pagerduty", "sms"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the alert channel is active.",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Timestamp when the alert channel was created.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"webhook": schema.ListNestedBlock{
				MarkdownDescription: "Webhook channel configuration. Exactly one config block matching the `type` must be provided.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				Validators: []validator.List{},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"url": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "The webhook endpoint URL. Must be HTTPS.",
						},
						"headers": schema.MapAttribute{
							Optional:            true,
							Sensitive:           true,
							ElementType:         types.StringType,
							MarkdownDescription: "Custom HTTP headers for the webhook request.",
						},
					},
				},
			},
			"slack": schema.ListNestedBlock{
				MarkdownDescription: "Slack channel configuration. Exactly one config block matching the `type` must be provided.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"webhook_url": schema.StringAttribute{
							Required:            true,
							Sensitive:           true,
							MarkdownDescription: "The Slack incoming webhook URL.",
						},
					},
				},
			},
			"pagerduty": schema.ListNestedBlock{
				MarkdownDescription: "PagerDuty channel configuration. Exactly one config block matching the `type` must be provided.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"routing_key": schema.StringAttribute{
							Required:            true,
							Sensitive:           true,
							MarkdownDescription: "The PagerDuty integration routing key.",
						},
					},
				},
			},
			"sms": schema.ListNestedBlock{
				MarkdownDescription: "SMS channel configuration. Exactly one config block matching the `type` must be provided.",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"phone_number": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Phone number in E.164 format (e.g., +14155551234).",
						},
					},
				},
			},
		},
	}
}

// Configure stores the provider-configured client for resource operations.
func (r *alertChannelResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// buildConfig builds the API config map from the nested block matching the channel type.
func (r *alertChannelResource) buildConfig(ctx context.Context, plan alertChannelResourceModel) (map[string]interface{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	config := make(map[string]interface{})

	channelType := plan.Type.ValueString()

	switch channelType {
	case "webhook":
		var webhooks []webhookModel
		diags.Append(plan.Webhook.ElementsAs(ctx, &webhooks, false)...)
		if diags.HasError() {
			return nil, diags
		}
		if len(webhooks) != 1 {
			diags.AddError("Invalid Configuration", "Exactly one `webhook` block is required when type is \"webhook\".")
			return nil, diags
		}
		config["url"] = webhooks[0].URL.ValueString()
		if !webhooks[0].Headers.IsNull() && !webhooks[0].Headers.IsUnknown() {
			headers := make(map[string]string)
			diags.Append(webhooks[0].Headers.ElementsAs(ctx, &headers, false)...)
			if diags.HasError() {
				return nil, diags
			}
			// Convert to map[string]interface{} for JSON marshalling.
			headersIface := make(map[string]interface{}, len(headers))
			for k, v := range headers {
				headersIface[k] = v
			}
			config["headers"] = headersIface
		}

	case "slack":
		var slacks []slackModel
		diags.Append(plan.Slack.ElementsAs(ctx, &slacks, false)...)
		if diags.HasError() {
			return nil, diags
		}
		if len(slacks) != 1 {
			diags.AddError("Invalid Configuration", "Exactly one `slack` block is required when type is \"slack\".")
			return nil, diags
		}
		// Map webhook_url in TF to url in API.
		config["url"] = slacks[0].WebhookURL.ValueString()

	case "pagerduty":
		var pds []pagerdutyModel
		diags.Append(plan.PagerDuty.ElementsAs(ctx, &pds, false)...)
		if diags.HasError() {
			return nil, diags
		}
		if len(pds) != 1 {
			diags.AddError("Invalid Configuration", "Exactly one `pagerduty` block is required when type is \"pagerduty\".")
			return nil, diags
		}
		config["routing_key"] = pds[0].RoutingKey.ValueString()

	case "sms":
		var smsList []smsModel
		diags.Append(plan.SMS.ElementsAs(ctx, &smsList, false)...)
		if diags.HasError() {
			return nil, diags
		}
		if len(smsList) != 1 {
			diags.AddError("Invalid Configuration", "Exactly one `sms` block is required when type is \"sms\".")
			return nil, diags
		}
		config["phone_number"] = smsList[0].PhoneNumber.ValueString()
	}

	return config, diags
}

// mapAPIToState maps an AlertChannel from the API into the resource model,
// preserving sensitive state values that the API may not return.
func (r *alertChannelResource) mapAPIToState(ctx context.Context, channel *AlertChannel, state *alertChannelResourceModel, prior *alertChannelResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	state.ID = types.StringValue(channel.ID)
	state.Type = types.StringValue(channel.Type)
	state.Enabled = types.BoolValue(channel.Enabled)
	state.CreatedAt = types.StringValue(channel.CreatedAt)

	// Initialize all blocks to null.
	state.Webhook = types.ListNull(types.ObjectType{AttrTypes: webhookAttrTypes})
	state.Slack = types.ListNull(types.ObjectType{AttrTypes: slackAttrTypes})
	state.PagerDuty = types.ListNull(types.ObjectType{AttrTypes: pagerdutyAttrTypes})
	state.SMS = types.ListNull(types.ObjectType{AttrTypes: smsAttrTypes})

	switch channel.Type {
	case "webhook":
		url := ""
		if v, ok := channel.Config["url"].(string); ok {
			url = v
		}

		// For headers (sensitive), prefer prior state if API returns nil/masked.
		var headersVal types.Map
		if apiHeaders, ok := channel.Config["headers"].(map[string]interface{}); ok && len(apiHeaders) > 0 {
			headersMap := make(map[string]attr.Value, len(apiHeaders))
			for k, v := range apiHeaders {
				if s, ok := v.(string); ok {
					headersMap[k] = types.StringValue(s)
				}
			}
			mv, d := types.MapValue(types.StringType, headersMap)
			diags.Append(d...)
			headersVal = mv
		} else if prior != nil && !prior.Webhook.IsNull() {
			// Preserve prior state headers for sensitive field.
			var priorWebhooks []webhookModel
			diags.Append(prior.Webhook.ElementsAs(ctx, &priorWebhooks, false)...)
			if !diags.HasError() && len(priorWebhooks) == 1 {
				headersVal = priorWebhooks[0].Headers
			}
		} else {
			headersVal = types.MapNull(types.StringType)
		}

		obj, d := types.ObjectValue(webhookAttrTypes, map[string]attr.Value{
			"url":     types.StringValue(url),
			"headers": headersVal,
		})
		diags.Append(d...)
		lv, d := types.ListValue(types.ObjectType{AttrTypes: webhookAttrTypes}, []attr.Value{obj})
		diags.Append(d...)
		state.Webhook = lv

	case "slack":
		// Map API url back to webhook_url. Sensitive — prefer prior state.
		webhookURL := ""
		if v, ok := channel.Config["url"].(string); ok && v != "" {
			webhookURL = v
		}
		if webhookURL == "" && prior != nil && !prior.Slack.IsNull() {
			var priorSlacks []slackModel
			diags.Append(prior.Slack.ElementsAs(ctx, &priorSlacks, false)...)
			if !diags.HasError() && len(priorSlacks) == 1 {
				webhookURL = priorSlacks[0].WebhookURL.ValueString()
			}
		}

		obj, d := types.ObjectValue(slackAttrTypes, map[string]attr.Value{
			"webhook_url": types.StringValue(webhookURL),
		})
		diags.Append(d...)
		lv, d := types.ListValue(types.ObjectType{AttrTypes: slackAttrTypes}, []attr.Value{obj})
		diags.Append(d...)
		state.Slack = lv

	case "pagerduty":
		// Sensitive — prefer prior state if API doesn't return it.
		routingKey := ""
		if v, ok := channel.Config["routing_key"].(string); ok && v != "" {
			routingKey = v
		}
		if routingKey == "" && prior != nil && !prior.PagerDuty.IsNull() {
			var priorPDs []pagerdutyModel
			diags.Append(prior.PagerDuty.ElementsAs(ctx, &priorPDs, false)...)
			if !diags.HasError() && len(priorPDs) == 1 {
				routingKey = priorPDs[0].RoutingKey.ValueString()
			}
		}

		obj, d := types.ObjectValue(pagerdutyAttrTypes, map[string]attr.Value{
			"routing_key": types.StringValue(routingKey),
		})
		diags.Append(d...)
		lv, d := types.ListValue(types.ObjectType{AttrTypes: pagerdutyAttrTypes}, []attr.Value{obj})
		diags.Append(d...)
		state.PagerDuty = lv

	case "sms":
		phoneNumber := ""
		if v, ok := channel.Config["phone_number"].(string); ok {
			phoneNumber = v
		}

		obj, d := types.ObjectValue(smsAttrTypes, map[string]attr.Value{
			"phone_number": types.StringValue(phoneNumber),
		})
		diags.Append(d...)
		lv, d := types.ListValue(types.ObjectType{AttrTypes: smsAttrTypes}, []attr.Value{obj})
		diags.Append(d...)
		state.SMS = lv
	}

	return diags
}

// Create creates a new alert channel.
func (r *alertChannelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan alertChannelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	config, diags := r.buildConfig(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := CreateAlertChannelInput{
		Type:   plan.Type.ValueString(),
		Config: config,
	}

	channel, err := r.client.CreateAlertChannel(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Alert Channel", err.Error())
		return
	}

	// If enabled is false, update after creation.
	if !plan.Enabled.ValueBool() {
		updated, err := r.client.UpdateAlertChannel(ctx, channel.ID, false)
		if err != nil {
			resp.Diagnostics.AddError("Error Disabling Alert Channel", err.Error())
			return
		}
		channel = updated
	}

	var state alertChannelResourceModel
	resp.Diagnostics.Append(r.mapAPIToState(ctx, channel, &state, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Read refreshes the resource state from the API.
func (r *alertChannelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state alertChannelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	channel, err := r.client.GetAlertChannel(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Alert Channel", err.Error())
		return
	}

	// If the channel was deleted out-of-band, remove it from state.
	if channel == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	// Pass prior state so sensitive fields can be preserved.
	prior := state
	resp.Diagnostics.Append(r.mapAPIToState(ctx, channel, &state, &prior)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update modifies an existing alert channel. Only `enabled` can be updated
// in place; config changes force recreation via RequiresReplace plan modifiers.
func (r *alertChannelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan alertChannelResourceModel
	var state alertChannelResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	channel, err := r.client.UpdateAlertChannel(ctx, state.ID.ValueString(), plan.Enabled.ValueBool())
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Alert Channel", err.Error())
		return
	}

	var updated alertChannelResourceModel
	resp.Diagnostics.Append(r.mapAPIToState(ctx, channel, &updated, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &updated)...)
}

// Delete removes the alert channel.
func (r *alertChannelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state alertChannelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteAlertChannel(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Deleting Alert Channel", err.Error())
	}
}

// ImportState allows importing an existing alert channel by ID.
func (r *alertChannelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

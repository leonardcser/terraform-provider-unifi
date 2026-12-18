package unifi

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	ui "github.com/ubiquiti-community/go-unifi/unifi"
	"github.com/ubiquiti-community/go-unifi/unifi/settings"
)

var (
	_ resource.Resource                = &settingChannelAIResource{}
	_ resource.ResourceWithConfigure   = &settingChannelAIResource{}
	_ resource.ResourceWithImportState = &settingChannelAIResource{}
	_ resource.ResourceWithIdentity    = &settingChannelAIResource{}
)

type settingChannelAIResource struct {
	client *Client
}

type settingChannelAIResourceModel struct {
	ID              types.String `tfsdk:"id"`
	Site            types.String `tfsdk:"site"`
	Enabled         types.Bool   `tfsdk:"enabled"`
	ExcludedDevices types.Set    `tfsdk:"excluded_devices"`
}

func NewSettingChannelAIResource() resource.Resource {
	return &settingChannelAIResource{}
}

func (r *settingChannelAIResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_setting_channel_ai"
}

func (r *settingChannelAIResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{Attributes: map[string]identityschema.Attribute{"id": identityschema.StringAttribute{RequiredForImport: true}}}
}

func (r *settingChannelAIResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the site-level Channel AI optimization and the devices it leaves alone.",
		Attributes: map[string]schema.Attribute{
			"id":      schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"site":    schema.StringAttribute{Optional: true, Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace(), stringplanmodifier.UseStateForUnknown()}},
			"enabled": schema.BoolAttribute{Required: true, MarkdownDescription: "Runs the scheduled Channel AI optimization."},
			"excluded_devices": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				MarkdownDescription: "Lowercase MAC addresses of access points whose channels Channel AI never changes. " +
					"The controller cannot clear the list once set, so it must keep at least one device; " +
					"omit the attribute to leave the list unmanaged.",
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					setvalidator.ValueStringsAre(stringvalidator.RegexMatches(
						regexp.MustCompile(`^([0-9a-f]{2}:){5}[0-9a-f]{2}$`),
						"must be a lowercase MAC address",
					)),
				},
			},
		},
	}
}

func (r *settingChannelAIResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *Client, got %T", req.ProviderData))
		return
	}
	r.client = client
}

func (r *settingChannelAIResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan settingChannelAIResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.Identity.SetAttribute(ctx, path.Root("id"), plan.ID)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *settingChannelAIResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state settingChannelAIResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	site := state.Site.ValueString()
	if site == "" {
		site = r.client.Site
	}
	base, setting, err := ui.GetSetting[*settings.RadioAi](r.client.ApiClient, ctx, site)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Channel AI Setting", err.Error())
		return
	}
	state.ID = types.StringValue(base.Id)
	state.Site = types.StringValue(site)
	state.Enabled = types.BoolValue(setting.Enabled)
	if !state.ExcludedDevices.IsNull() {
		devices, diags := types.SetValueFrom(ctx, types.StringType, setting.ExcludeDevices)
		resp.Diagnostics.Append(diags...)
		state.ExcludedDevices = devices
	}
	resp.Diagnostics.Append(resp.Identity.SetAttribute(ctx, path.Root("id"), state.ID)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *settingChannelAIResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan settingChannelAIResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.Identity.SetAttribute(ctx, path.Root("id"), plan.ID)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *settingChannelAIResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

func (r *settingChannelAIResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("site"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func (r *settingChannelAIResource) apply(ctx context.Context, model *settingChannelAIResourceModel, diags *diag.Diagnostics) {
	site := model.Site.ValueString()
	if site == "" {
		site = r.client.Site
	}
	base, setting, err := ui.GetSetting[*settings.RadioAi](r.client.ApiClient, ctx, site)
	if err != nil {
		diags.AddError("Error Reading Channel AI Setting", err.Error())
		return
	}
	setting.Enabled = model.Enabled.ValueBool()
	if !model.ExcludedDevices.IsNull() {
		var devices []string
		diags.Append(model.ExcludedDevices.ElementsAs(ctx, &devices, false)...)
		if diags.HasError() {
			return
		}
		setting.ExcludeDevices = devices
	}
	if err := r.client.UpdateSetting(ctx, site, setting); err != nil {
		diags.AddError("Error Updating Channel AI Setting", err.Error())
		return
	}
	model.ID = types.StringValue(base.Id)
	model.Site = types.StringValue(site)
}

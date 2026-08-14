package interfaces

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/errs"
	"github.com/browningluke/opnsense-go/pkg/opnsense"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &vxlanResource{}
var _ resource.ResourceWithConfigure = &vxlanResource{}
var _ resource.ResourceWithImportState = &vxlanResource{}

func newVxlanResource() resource.Resource {
	return &vxlanResource{}
}

// vxlanResource defines the resource implementation.
type vxlanResource struct {
	client opnsense.Client
}

func (r *vxlanResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_interfaces_vxlan"
}

func (r *vxlanResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = vxlanResourceSchema()
}

func (r *vxlanResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	apiClient, ok := req.ProviderData.(*api.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *opnsense.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = opnsense.NewClient(apiClient)
}

// nextVxlanDeviceId returns the smallest positive integer not already used as
// a deviceId by an existing VXLAN entry. deviceId is nominally an
// "AutoNumberField" in the OPNsense model, but the API rejects addItem calls
// that omit it - the caller (normally the UI) is expected to supply it.
//
// GetVxlanAll only sees entries managed through the vxlan_settings model. A
// vxlanN device can also exist because it was created some other way (e.g.
// a legacy/manual config predating that model), in which case it's invisible
// there but still occupies the device name - OPNsense will then refuse to
// bring up a second interface with the same name. So the real interface list
// from OverviewGet is checked too, and its vxlanN device names are unioned in.
func nextVxlanDeviceId(ctx context.Context, client opnsense.Client) (string, error) {
	existing, err := client.Interfaces().GetVxlanAll(ctx)
	if err != nil {
		return "", err
	}

	used := make(map[int]bool, len(existing))
	for _, v := range existing {
		if n, err := strconv.Atoi(v.DeviceId); err == nil {
			used[n] = true
		}
	}

	overview, err := client.Interfaces().OverviewGet(ctx)
	if err != nil {
		return "", err
	}
	for _, row := range overview.Rows {
		if n, ok := strings.CutPrefix(row.Device, "vxlan"); ok {
			if id, err := strconv.Atoi(n); err == nil {
				used[id] = true
			}
		}
	}

	// Observed existing deviceIds start at 1, not 0.
	for n := 1; ; n++ {
		if !used[n] {
			return strconv.Itoa(n), nil
		}
	}
}

func (r *vxlanResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *vxlanResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// deviceId is required by the API but not user-configurable in this
	// resource - compute the next free one, mirroring what the OPNsense UI does.
	deviceId, err := nextVxlanDeviceId(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to determine next free VXLAN device ID, got error: %s", err))
		return
	}
	data.DeviceId = types.StringValue(deviceId)

	// Convert TF schema OPNsense struct
	vxlan, err := convertVxlanSchemaToStruct(data)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to parse vxlan, got error: %s", err))
		return
	}

	// Add VXLAN to OPNsense interfaces
	id, err := r.client.Interfaces().AddVxlan(ctx, vxlan)
	if err != nil {
		if id != "" {
			data.Id = types.StringValue(id)

			// Read back so state captures API-normalised values (defaults,
			// sorting, trimming); fall back to plan-only state if the
			// read-back fails so the upstream resource isn't orphaned.
			if readStruct, readErr := r.client.Interfaces().GetVxlan(ctx, id); readErr == nil {
				if readModel, convErr := convertVxlanStructToSchema(readStruct); convErr == nil {
					readModel.Id = data.Id
					data = readModel
				}
			}

			resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		}

		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to create vxlan, got error: %s", err))
		return
	}

	// Tag new resource with ID from OPNsense
	data.Id = types.StringValue(id)

	// Write logs using the tflog package
	tflog.Trace(ctx, "created a resource")

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *vxlanResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *vxlanResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get VXLAN from OPNsense core API
	vxlan, err := r.client.Interfaces().GetVxlan(ctx, data.Id.ValueString())
	if err != nil {
		var notFoundError *errs.NotFoundError
		if errors.As(err, &notFoundError) {
			tflog.Warn(ctx, fmt.Sprintf("vxlan not present in remote, removing from state"))
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read vxlan, got error: %s", err))
		return
	}

	// Convert OPNsense struct to TF schema
	vxlanModel, err := convertVxlanStructToSchema(vxlan)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read vxlan, got error: %s", err))
		return
	}

	// ID cannot be added by convert... func, have to add here
	vxlanModel.Id = data.Id

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &vxlanModel)...)
}

func (r *vxlanResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *vxlanResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Convert TF schema OPNsense struct
	vxlan, err := convertVxlanSchemaToStruct(data)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to parse vxlan, got error: %s", err))
		return
	}

	// Update VXLAN in OPNsense core
	err = r.client.Interfaces().UpdateVxlan(ctx, data.Id.ValueString(), vxlan)
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to create vxlan, got error: %s", err))
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *vxlanResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *vxlanResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.Interfaces().DeleteVxlan(ctx, data.Id.ValueString())

	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to delete vxlan, got error: %s", err))
		return
	}
}

func (r *vxlanResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

package interfaces

import (
	"github.com/browningluke/opnsense-go/pkg/api"
	"github.com/browningluke/opnsense-go/pkg/interfaces"
	"github.com/browningluke/terraform-provider-opnsense/internal/tools"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// vxlanResourceModel describes the resource data model.
type vxlanResourceModel struct {
	VxlanId    types.Int64  `tfsdk:"vxlan_id"`
	Local      types.String `tfsdk:"local"`
	LocalPort  types.Int64  `tfsdk:"local_port"`
	Remote     types.String `tfsdk:"remote"`
	RemotePort types.Int64  `tfsdk:"remote_port"`
	Group      types.String `tfsdk:"group"`
	Interface  types.String `tfsdk:"interface"`
	DeviceId   types.String `tfsdk:"device_id"`

	Id types.String `tfsdk:"id"`
}

func vxlanResourceSchema() schema.Schema {
	return schema.Schema{
		Version: 1,

		MarkdownDescription: "VXLAN tunnels can be used to build an overlay network on top of an existing (unicast or multicast) IP network.",

		Attributes: map[string]schema.Attribute{
			"vxlan_id": schema.Int64Attribute{
				MarkdownDescription: "VXLAN Network Identifier (VNI).",
				Required:            true,
				Validators: []validator.Int64{
					int64validator.Between(0, 16777215),
				},
			},
			"local": schema.StringAttribute{
				MarkdownDescription: "Local tunnel endpoint address.",
				Required:            true,
			},
			"local_port": schema.Int64Attribute{
				MarkdownDescription: "Local port to listen on. Defaults to `-1` (OPNsense default, `4789`).",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
			},
			"remote": schema.StringAttribute{
				MarkdownDescription: "Remote tunnel endpoint address for unicast operation. Mutually exclusive with `group`. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"remote_port": schema.Int64Attribute{
				MarkdownDescription: "Remote port to send to. Defaults to `-1` (OPNsense default, `4789`).",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(-1),
			},
			"group": schema.StringAttribute{
				MarkdownDescription: "Multicast group address for multicast operation. Mutually exclusive with `remote`. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"interface": schema.StringAttribute{
				MarkdownDescription: "Interface to use for multicast group membership. Only relevant when `group` is set. Defaults to `\"\"`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"device_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Server-assigned numeric ID; part of the generated `vxlanN` interface device name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "UUID of the VXLAN tunnel.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func vxlanDataSourceSchema() dschema.Schema {
	return dschema.Schema{
		MarkdownDescription: "VXLAN tunnels can be used to build an overlay network on top of an existing (unicast or multicast) IP network.",

		Attributes: map[string]dschema.Attribute{
			"id": dschema.StringAttribute{
				MarkdownDescription: "UUID of the resource.",
				Required:            true,
			},
			"vxlan_id": dschema.Int64Attribute{
				MarkdownDescription: "VXLAN Network Identifier (VNI).",
				Computed:            true,
			},
			"local": dschema.StringAttribute{
				MarkdownDescription: "Local tunnel endpoint address.",
				Computed:            true,
			},
			"local_port": dschema.Int64Attribute{
				MarkdownDescription: "Local port to listen on.",
				Computed:            true,
			},
			"remote": dschema.StringAttribute{
				MarkdownDescription: "Remote tunnel endpoint address for unicast operation.",
				Computed:            true,
			},
			"remote_port": dschema.Int64Attribute{
				MarkdownDescription: "Remote port to send to.",
				Computed:            true,
			},
			"group": dschema.StringAttribute{
				MarkdownDescription: "Multicast group address for multicast operation.",
				Computed:            true,
			},
			"interface": dschema.StringAttribute{
				MarkdownDescription: "Interface to use for multicast group membership.",
				Computed:            true,
			},
			"device_id": dschema.StringAttribute{
				MarkdownDescription: "Server-assigned numeric ID; part of the generated `vxlanN` interface device name.",
				Computed:            true,
			},
		},
	}
}

func convertVxlanSchemaToStruct(d *vxlanResourceModel) (*interfaces.Vxlan, error) {
	return &interfaces.Vxlan{
		// deviceId is required by the API on both add and update. d.DeviceId
		// must already be populated by the caller (Create computes the next
		// free one; Update/Read carry it over from state via the schema's
		// UseStateForUnknown plan modifier).
		DeviceId:   d.DeviceId.ValueString(),
		VxlanId:    tools.Int64ToString(d.VxlanId.ValueInt64()),
		Local:      d.Local.ValueString(),
		LocalPort:  tools.Int64ToStringNegative(d.LocalPort.ValueInt64()),
		Remote:     d.Remote.ValueString(),
		RemotePort: tools.Int64ToStringNegative(d.RemotePort.ValueInt64()),
		Group:      d.Group.ValueString(),
		Device:     api.SelectedMap(d.Interface.ValueString()),
	}, nil
}

func convertVxlanStructToSchema(d *interfaces.Vxlan) (*vxlanResourceModel, error) {
	return &vxlanResourceModel{
		VxlanId:    tools.StringToInt64Null(d.VxlanId),
		Local:      types.StringValue(d.Local),
		LocalPort:  types.Int64Value(tools.StringToInt64(d.LocalPort)),
		Remote:     types.StringValue(d.Remote),
		RemotePort: types.Int64Value(tools.StringToInt64(d.RemotePort)),
		Group:      types.StringValue(d.Group),
		Interface:  types.StringValue(d.Device.String()),
		DeviceId:   types.StringValue(d.DeviceId),
	}, nil
}

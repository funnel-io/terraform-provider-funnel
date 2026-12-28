package resources

import (
	"context"
	"fmt"
	"terraform-provider-funnel/provider/common"
	"terraform-provider-funnel/provider/funnel"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &GCSResource{}
var _ resource.ResourceWithImportState = &GCSResource{}
var _ resource.ResourceWithValidateConfig = &GCSResource{}

func NewGCSResource() resource.Resource {
	return &GCSResource{}
}

type GCSResource struct {
	config *common.FunnelProviderModel
}

type FunnelGCSDestination struct {
	FileNameTemplate types.String `tfsdk:"file_name_template"`
	Path             types.String `tfsdk:"path"`
	Bucket           types.String `tfsdk:"bucket"`
	GZip             types.Bool   `tfsdk:"gzip"`
	CredentialsRef   types.String `tfsdk:"credentials_ref"`
	FileFormat       types.String `tfsdk:"file_format"`
}

type FunnelGCSResource struct {
	Destination FunnelGCSDestination `tfsdk:"destination"`
	common.ExportShared
}

type FunnelGCSDestinationJSON struct {
	Type             string `json:"type"`
	FileNameTemplate string `json:"outputIdTemplate"`
	Path             string `json:"path"`
	Bucket           string `json:"bucket"`
	GZip             bool   `json:"gzip"`
	CredentialsRef   string `json:"credentialsRef"`
	// Sent to the API as format.type.
	FileFormat string `json:"-"`
	// Can't be configured via Terraform currently.
	SummaryFileFormat     string `json:"summaryFileFormat"`
	SummaryFileIdTemplate string `json:"summaryFileIdTemplate"`
	SchemaFileFormat      string `json:"schemaFileFormat"`
	SchemaFileIdTemplate  string `json:"schemaFileIdTemplate"`
}

type FunnelGCSJSON struct {
	Destination FunnelGCSDestinationJSON `json:"destination"`
	common.ExportSharedJSON
}

func (r *GCSResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_gcs_export"
}

func (r *GCSResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = common.GetExportSchema(schema.SingleNestedAttribute{
		MarkdownDescription: "Google Cloud Storage destination.",
		Required:            true,
		Attributes: map[string]schema.Attribute{
			"file_name_template": schema.StringAttribute{
				MarkdownDescription: "File name for each exported part, including the extension, such as `funnel_export_{startYYYY}_{startMM}.csv`. It can include folders, such as `data/funnel_export.csv`. `.gz` is added when `gzip` is `true`. Use the placeholders `{startYYYY}`, `{startMM}`, `{startDD}`, `{startDate}` or `{endDate}` to give each part from `partition_by` a unique name. You can also use `{runId}`, `{runDate}`, `{runHour}`, `{workspaceId}` or `{dataShareId}`, for example to make the name unique per run or workspace. Must not be empty.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"path": schema.StringAttribute{
				MarkdownDescription: "Folder in the bucket to write the files to, such as `marketing-data`. Must be 1-1024 characters.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 1024),
				},
			},
			"bucket": schema.StringAttribute{
				MarkdownDescription: "Name of the Cloud Storage bucket to export to. Must be 3-222 characters, contain only lowercase letters, digits, `.`, `-` and `_`, and start and end with a letter or digit.",
				Required:            true,
				Validators: []validator.String{
					common.GcsBucketValidator(),
				},
			},
			"gzip": schema.BoolAttribute{
				MarkdownDescription: "Whether to gzip the exported files. Defaults to `true` for `csv` and `tsv`. Parquet files are already compressed, so it is always `false` for `parquet` and can't be set to `true`.",
				Optional:            true,
				Computed:            true,
			},
			"credentials_ref": schema.StringAttribute{
				MarkdownDescription: "Reference to the Funnel credential used to authenticate with Google Cloud Storage.",
				Optional:            true,
			},
			"file_format": schema.StringAttribute{
				MarkdownDescription: "File format of the export. One of: `csv`, `tsv`, or `parquet`.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("csv", "tsv", "parquet"),
				},
			},
		},
	}, "Exports data from a Funnel workspace to files in Google Cloud Storage on a schedule.")
}

// Parquet is already compressed, so the API never gzips it.
func (r *GCSResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var fileFormat types.String
	var gzip types.Bool
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("destination").AtName("file_format"), &fileFormat)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("destination").AtName("gzip"), &gzip)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if fileFormat.ValueString() == "parquet" && gzip.ValueBool() {
		resp.Diagnostics.AddAttributeError(
			path.Root("destination").AtName("gzip"),
			"Invalid gzip for Parquet",
			"Parquet files are already compressed, so gzip can't be true when file_format is parquet.",
		)
	}
}

func (r *GCSResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	config, ok := req.ProviderData.(*common.FunnelProviderModel)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *FunnelProviderModel, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.config = config
}

func (r *GCSResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data FunnelGCSResource

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respObj, err := createExport(
		ctx,
		r.config,
		data,
	)
	if err != nil {
		if err.StatusCode == 409 {
			resp.Diagnostics.AddError(
				"Export in the same workspace with same destination configuration already exists",
				fmt.Sprintf("An export with the same configuration already exists: %v", err.Details),
			)
			return
		}
		resp.Diagnostics.AddError(
			"Error Creating GCS Export",
			"Could not create GCS export: "+err.Error(),
		)
		return
	}

	// Set the ID from the API response
	data.Id = types.StringValue(respObj.Id)
	data.Destination.GZip = types.BoolValue(respObj.Destination.GZip)

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *GCSResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data FunnelGCSResource

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	export, err := getExport(
		ctx,
		r.config,
		data.Workspace.ValueString(),
		data.Id.ValueString(),
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading GCS Export",
			"Could not read GCS export ID "+data.Id.ValueString()+": "+err.Error(),
		)
		return
	}

	// If export not found, remove from state
	if export == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	// Merge API response with state - preserve ID and workspace, prefer API values for everything else
	export.Id = data.Id
	export.Workspace = data.Workspace
	common.NormalizeExport(&export.ExportShared, &data.ExportShared)

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &export)...)
}

func (r *GCSResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data FunnelGCSResource

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	respObj, err := updateExport(
		ctx,
		r.config,
		data,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating GCS Export",
			"Could not update export ID "+data.Id.ValueString()+": "+err.Error(),
		)
		return
	}

	data.Destination.GZip = types.BoolValue(respObj.Destination.GZip)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *GCSResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data FunnelGCSResource

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	err := deleteGCSExport(
		ctx,
		r.config,
		data.Workspace.ValueString(),
		data.Id.ValueString(),
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Deleting GCS Export",
			"Could not delete GCS export ID "+data.Id.ValueString()+": "+err.Error(),
		)
		return
	}
}

func (r *GCSResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	workspaceID, exportID, err := common.ParseExportImportID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Import ID", err.Error())
		return
	}

	export, err := getExport(ctx, r.config, workspaceID, exportID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Importing GCS Export",
			"Could not read GCS export ID "+exportID+" from workspace "+workspaceID+": "+err.Error(),
		)
		return
	}
	if export == nil {
		resp.Diagnostics.AddError("Export Not Found", "Export ID "+exportID+" was not found in workspace "+workspaceID)
		return
	}

	export.Id = types.StringValue(exportID)
	export.Workspace = types.StringValue(workspaceID)
	common.NormalizeExport(&export.ExportShared, nil)

	resp.Diagnostics.Append(resp.State.Set(ctx, export)...)
}

func getExport(ctx context.Context, config *common.FunnelProviderModel, accountId string, id string) (*FunnelGCSResource, error) {
	respObj, err := funnel.GetWorkspaceEntity[FunnelGCSJSON](ctx, "exports", config, accountId, id)
	if funnel.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Validate that the export is a GCS export
	if respObj.Destination.Type != "gcs" {
		return nil, fmt.Errorf("export %s is not a GCS export (type: %s)", id, respObj.Destination.Type)
	}

	common.ExportFromAPI(&respObj.ExportSharedJSON)
	respObj.Destination.FileFormat = respObj.Format.Type
	if respObj.Destination.FileFormat == "raw" {
		respObj.Destination.FileFormat = "parquet"
	}

	export, err := common.ConvertJSONToTF[FunnelGCSJSON, FunnelGCSResource](respObj)
	if err != nil {
		return nil, err
	}

	return &export, nil
}

func createExport(ctx context.Context, config *common.FunnelProviderModel, model FunnelGCSResource) (FunnelGCSJSON, *funnel.APIError) {
	data, err := common.ConvertTFToJSON[FunnelGCSResource, FunnelGCSJSON](model)
	if err != nil {
		return FunnelGCSJSON{}, &funnel.APIError{Message: fmt.Sprintf("Could not convert to API format: %v", err)}
	}

	prepareGCSExportData(&data, model)

	return funnel.CreateWorkspaceEntity[FunnelGCSJSON, FunnelGCSJSON](ctx, "exports", config, model.Workspace.ValueString(), data)
}

func updateExport(ctx context.Context, config *common.FunnelProviderModel, model FunnelGCSResource) (FunnelGCSJSON, error) {
	data, err := common.ConvertTFToJSON[FunnelGCSResource, FunnelGCSJSON](model)
	if err != nil {
		return FunnelGCSJSON{}, &funnel.APIError{Message: fmt.Sprintf("Could not convert to API format: %v", err)}
	}

	prepareGCSExportData(&data, model)

	return funnel.UpdateWorkspaceEntity[FunnelGCSJSON, FunnelGCSJSON](ctx, "exports", config, model.Workspace.ValueString(), model.Id.ValueString(), data)
}

func deleteGCSExport(ctx context.Context, config *common.FunnelProviderModel, accountId string, id string) error {
	return funnel.DeleteWorkspaceEntity(ctx, "exports", config, accountId, id)
}

// Mutating the GCS export data before sending to the API with defaults and conversions.
func prepareGCSExportData(data *FunnelGCSJSON, model FunnelGCSResource) {
	common.ExportToAPI(&data.ExportSharedJSON, "gcs")
	data.Destination.Type = "gcs"
	// gzip defaults to true, except for Parquet which is already compressed.
	gzip := model.Destination.GZip
	data.Destination.GZip = model.Destination.FileFormat.ValueString() != "parquet" && (gzip.IsNull() || gzip.IsUnknown() || gzip.ValueBool())
	data.Destination.SchemaFileFormat = "sql"
	data.Destination.SchemaFileIdTemplate = "{runId}/funnel_schema"
	data.Destination.SummaryFileFormat = "csv"
	data.Destination.SummaryFileIdTemplate = "{runId}/funnel_summary"
	data.Format.Type = data.Destination.FileFormat
	if data.Format.Type == "parquet" {
		data.Format.Type = "raw"
	}
}

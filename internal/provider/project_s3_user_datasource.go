package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/syseleven/terraform-provider-sys11iam/internal/clients/iam"
	"github.com/syseleven/terraform-provider-sys11iam/internal/datasource_organization_project_s3_user"
)

var _ datasource.DataSource = &projectS3UserDataSource{}

func NewProjectS3UserDataSource() datasource.DataSource {
	return &projectS3UserDataSource{}
}

type projectS3UserDataSource struct {
	client *iam.Client
}

func (r *projectS3UserDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_project_s3_user"
}

func (r *projectS3UserDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = datasource_organization_project_s3_user.OrganizationProjectS3UserDataSourceSchema(ctx)
}

func (r *projectS3UserDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*iam.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *iam.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *projectS3UserDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data datasource_organization_project_s3_user.OrganizationProjectS3UserModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Reading S3 user by name.")
	response, err := r.client.GetProjectS3UserByName(data.OrgId.ValueString(), data.ProjectId.ValueString(), data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading S3 user",
			fmt.Sprintf("Could not read S3 user %q in project %s: %s", data.Name.ValueString(), data.ProjectId.ValueString(), err.Error()),
		)
		return
	}
	if response.ID == "" {
		resp.Diagnostics.AddError(
			"S3 user not found",
			"The S3 user lookup did not return a user.",
		)
		return
	}

	data.Id = types.StringValue(response.ID)
	data.Description = types.StringValue(response.Description)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

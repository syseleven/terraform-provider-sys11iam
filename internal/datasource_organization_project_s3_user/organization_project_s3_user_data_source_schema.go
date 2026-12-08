package datasource_organization_project_s3_user

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// OrganizationProjectS3UserDataSourceSchema configures the S3 user data source
// for lookup by name within an organization project.
func OrganizationProjectS3UserDataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"org_id": schema.StringAttribute{
				Required:            true,
				Description:         "The UUID of the organization containing the S3 user.",
				MarkdownDescription: "The UUID of the organization containing the S3 user.",
			},
			"project_id": schema.StringAttribute{
				Required:            true,
				Description:         "The UUID of the project containing the S3 user.",
				MarkdownDescription: "The UUID of the project containing the S3 user.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile("^[a-f0-9]{8}[a-f0-9]{4}4[a-f0-9]{3}[89ab][a-f0-9]{3}[a-f0-9]{12}$"), ""),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				Description:         "The name of the S3 user.",
				MarkdownDescription: "The name of the S3 user.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(3, 62),
					stringvalidator.RegexMatches(regexp.MustCompile("^[a-z0-9]+(?:-[a-z0-9]+)*$"), ""),
				},
			},
			"id": schema.StringAttribute{
				Computed:            true,
				Description:         "The S3 user ID (UUID).",
				MarkdownDescription: "The S3 user ID (UUID).",
			},
			"description": schema.StringAttribute{
				Computed:            true,
				Description:         "The description of the S3 user.",
				MarkdownDescription: "The description of the S3 user.",
			},
		},
	}
}

type OrganizationProjectS3UserModel struct {
	OrgId       types.String `tfsdk:"org_id"`
	ProjectId   types.String `tfsdk:"project_id"`
	Name        types.String `tfsdk:"name"`
	Id          types.String `tfsdk:"id"`
	Description types.String `tfsdk:"description"`
}

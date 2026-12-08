# sys11iam_organization_project_s3_user

Get an S3 user by name within an organization project.

## Example Usage

Look up an S3 user by name:

```hcl
data "sys11iam_organization_project_s3_user" "tests3user" {
  org_id     = data.sys11iam_organization.testorg.id
  project_id = data.sys11iam_organization_project.observability.id
  name       = "tests3user"
}
```

## Argument Reference

The following arguments are supported:

- **`org_id`** - The UUID of the organization containing the S3 user.
- **`project_id`** - The UUID of the project containing the S3 user.
- **`name`** - The name of the S3 user.

## Attributes Reference

The following attributes are exported:

- **`id`** - The S3 user ID (UUID).
- **`description`** - The description of the S3 user.

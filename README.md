# safe-pg-migrator

> [!info] WIP
> This project is in its early stage where the goals are still defined.

The main idea is to keep using normal sql syntax, for if you mess up something really bad or just don't want to use this tool you can switch to simple sql version migration tools without depending on this.

The core if this project is Stripes pg-schema-diff project, which is already great at what is does.
This projects extends pg-schema-diff to make it more secure and find the balance between not writing migrations at all, i.e. using the declerative approch and still having the safty of not losing data but rather drop tables and columns safly.

This should be achived by letting the user provide a whilelist of tables, columns, idexes etc. that are safe to drop, this approch would be very safe to use because there will be no data lose if not explicitly stated.
This file could look like this:

```yaml
# spgm-policy.yaml
policy:
  safe-deletion:
    enabled: true
    self_healing: true # Remove cleaup comments if reverted
    deleteEmptyImidetly: true # Don't add the only after period if the column/table is ready empty
    onlyAfter: 5d # 5 days; Add a comment with deprectaed_at and drop_after time stamp in the comment

  allow_destructive:
    tables:
      - legacy_users
      - old_audit_logs

    columns:
      - users.middle_name
      - orders.temp_id
  scripts:
    preScripts:
      - ./scripts/01_prepare_table.sql
    postScripts:
      - ./scrips/01_backfill_user_names.sql
```

Another way is to check postgres metadata to make sure the table is unused before dropping.
There is a option to specify a certain time, like 2 weeks after which old tables are deleted. This makes sure that if a table was just used recently it will not get dropped.

## Approve Workflow

The user should be able to enable a web UI which automatically launches if there are autostanding migrations.
Certain users or groups can have permissions to approve migrations, this is done by connecting to an IdP for example GitHub and allowing all maintainers in the org approve migrations.

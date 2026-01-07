# safe-pg-migrator

The core if this project is Stripes pg-schema-diff project, which is already great at what is does.
This projects extends pg-schema-diff to make it more secure and find the balance between not writing migrations at all, i.e. using the declerative approch and still having the safty of not losing data but rather drop tables and columns safly.

This should be achived by letting the user provide a whilelist of tables, columns, idexes etc. that are safe to drop, this approch would be very safe to use because there will be no data lose if not explicitly stated.
This file could look like this:
```yaml
# deprecated.yaml
tables:
  - legacy_users
  - old_audit_logs

columns:
  - users.middle_name
  - orders.temp_id
```

Another way is to check postgres metadata to make sure the table is unused before dropping. 
There is a option to specify a certain time, like 2 weeks after which old tables are deleted. This makes sure that if a table was just used recently it will not get dropped.

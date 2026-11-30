# Migrations

Embedded by `migrations.FS` (spec 00) and applied by the runner in spec 01.

Naming: `NNNN_name.up.sql` (`0001_init.up.sql`). One transaction per file,
versions recorded in `schema_migrations`. Files are applied in lexical order.

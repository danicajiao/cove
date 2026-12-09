# Seed data

Demo data for staging and local or test databases. `scripts/seed.sh` applies
every `NNN_<service>_<name>.sql` file here in file-name order, after the
migrations. It never runs on prod.

Each file runs in one transaction on every run, with no tracking table, so it
must be idempotent. See "Seed data" in
[docs/DATABASE_MIGRATIONS.md](../docs/DATABASE_MIGRATIONS.md#seed-data) for
what belongs here and how to write a file.

Development
===========

Useful development information.

Docker compose commands and shortcuts
-------------------------------------

Aliases in `~/.bash_aliases` to build, run and stop the services in the compose file.

```bash
alias dcup='docker compose up --build --detach --remove-orphans'
alias down='docker compose down --remove-orphans && docker system prune --force'
```

### Access Redis

```bash
docker compose exec -it redis redis-cli
```

### Access the database

```bash
docker compose exec -it postgres psql -U xxx -d xxx
```

`-U` is the user, and `-d` is the database.

Profiling
---------

While logged in as admin visit the `/debug/heap` endpoint and the file will download. Rename it to `heap1`.  
Stress the app locally by using:

```bash
for i in {1..5000}; do curl -s http://localhost:5000/ > /dev/null; done &
for i in {1..5000}; do curl -s http://localhost:5000/ > /dev/null; done &
for i in {1..5000}; do curl -s http://localhost:5000/ > /dev/null; done &
wait
```

Visit the `/debug/heap` endpoint again and download another heap profile file. Rename it to `heap2`.  
Run a profile which will compare the base (`heap1`) and the next profile (`heap2`):

```bash
go tool pprof -base heap1 heap2
```

Once inside the `pprof` CLI run `top`, or `top20` to see if there's memory increase.

Tests
-----

Produce coverage report and heat map.

```bash
go test -race -coverprofile=cover.out ./... &&
go tool cover -html=cover.out -o cover.html
```

Target specific package.

```bash
go test -race -coverprofile=cover.out ./internal/integrations/gemini &&
go tool cover -html=cover.out -o cover.html
```

Dumping/Restorng the DB
-----------------------

Run `export HISTCONTROL=ignorespace` so you're able to hide bash commands from the history if they start with empty space. This is probably already set on your system in the `~/.bashrc` file, but to be sure run it, there's no harm.

Export the database URL vars you'll need. Leave an empty space before the export commands. From now on you can use these variables in dump and restore commands.

```bash
 export PROD_DB_URL=postgresql://user:password@host:port/dbname
```

The flag `-a` determines if you want to dump or restore the data with or without the schema. Include `-a` if you want the **DATA ONLY**.  
These are the available dump formats.

```bash
-Fc = custom format (compressed, flexible)
-Ft = tar format
-Fp = plain SQL
-Fd = directory format
```

Dump from a remote database using URL. On the fly we're creating, running - and when done removing - our own temporary `postgres:16.3` container to match the remote postgres version.

```bash
docker run --rm -e PROD_DB_URL postgres:16.3 pg_dump -Fc -d $PROD_DB_URL > db.dump
```

Dump from a running postgres container. Note, we're using `exec` to execute a command within the container.

```bash
docker compose exec -T <service_name> pg_dump -U <user> -Fc <db_name> > db.dump
```

Restore the database if the dump is plain SQL.

```bash
docker compose exec -T <service_name> psql -U <user> -d <user> < db.dump
```

Restore the database if the dump is NOT plain SQL.

```bash
docker compose exec -T <service_name> pg_restore -U <user> -d <db_name> --clean --no-owner < db.dump
```

Golang migration commands
-------------------------

Here's a little [PostgreSQL golang-migrate tutorial](https://github.com/golang-migrate/migrate/blob/master/database/postgres/TUTORIAL.md).

Install the `golang-migrate` library.

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Export the database URL in a variable. The empty space at the beginning is important so the command is not saved in the bash history. Change the values in the URL string accordingly.

```bash
 export DATABASE_URL='postgres://username:password@host:port/database?sslmode=disable'
```

You can bind a remote database locally if you have SSH access to the server, that is postgres needs to listen on `5432` on the host, meaning if postgres is a docker container its port needs to be mapped to `127.0.0.1:5432` on the host.

```bash
ssh -NL 5432:127.0.0.1:5432 user@ip
```

Check the current version.

```bash
migrate -path migrations -database $DATABASE_URL version
```

Create a specific migration file.

```bash
migrate create -ext sql -dir migrations -seq file_name
```

Migrate up/forward. Supply how many steps you want to go up.

```bash
migrate -path migrations -database $DATABASE_URL up <steps>
```

Migrate down/backward. Supply how many steps you want to go down.

```bash
migrate -path migrations -database $DATABASE_URL down <steps>
```

Force a version. Useful for rollback from a dirty version to the previous version and trying again, or if you want to force a current dirty version you are sure it went okay.

```bash
migrate -path migrations -database $DATABASE_URL force <version_number>
```

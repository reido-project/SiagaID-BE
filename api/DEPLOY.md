# API deployment

## Docker

From the `api` directory:

```sh
docker build -t siagaid-api .
docker run --rm -p 8080:8080 --env-file ../.env siagaid-api
```

The container requires the database settings described in the repository's
`.env.example`. `PORT` is used when provided by the hosting platform; local
Docker runs default to port 8080. The `/healthz` endpoint returns HTTP 200.

## Render

The repository root contains `render.yaml`. In Render, create a new Blueprint
from this repository and deploy it. The Blueprint creates a Docker web service
and a managed PostgreSQL database, and wires the database connection settings
to the API. Enter a `GEMINI_API_KEY` in Render when prompted; it is needed for
the assistant endpoint.

Before the API can serve database-backed endpoints, apply the initial database
schema from
`external/nodejs/prisma/migrations/20261221021515_init/migration.sql` to the
created PostgreSQL database. The API container does not run schema migrations.
Use the database's internal connection details from Render for this step.

The managed database plan is set to `0.1c-256mb` in `render.yaml`; change it
there if the deployment needs a different capacity.

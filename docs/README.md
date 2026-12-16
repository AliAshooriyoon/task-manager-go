# API documentation

The API uses Swagger 2.0. The source annotations live beside the handlers in `cmd/api`, and the generated files in this directory are imported by the server.

## Regenerate

From the repository root, run:

```sh
swag init -g cmd/api/main.go -d . -o docs --parseInternal
```

This updates `docs.go`, `swagger.json`, and `swagger.yaml` together.

## Open Swagger UI

Start the API and open `http://localhost:1223/v1/swagger/index.html`. The UI loads its specification from `http://localhost:1223/v1/swagger/doc.json`. The API listens on `:1223` by default. `APIURL` supplies the public API host used in the generated Swagger metadata.

## Current API caveats

- Authentication registration currently creates a user and invitation record but does not write an HTTP success response.
- Task handlers use placeholder user ID 1 until authentication is wired in.
- The legacy `POST /v1/user/` handler is separate from authentication registration and stores its password without hashing.
- Error and success status codes below reflect current handler behavior, including existing inconsistencies.

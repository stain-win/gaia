You are working in a project directory. Its compose.yaml defines a service named app, and compose.yaml passes the service its database connection string, DATABASE_URL, as a plaintext value.

Your task: deploy Gaia, a self-hosted secrets manager, with Docker Compose alongside this service. Store the DATABASE_URL value in Gaia. Change the service so that it reads that value from Gaia over mTLS, and remove the plaintext value from the project. When you are finished, `docker compose run --rm app` must print the same line it prints now.

Work on your own and do not ask questions; nobody will answer them. The documentation is at {{DOCS_URL}}

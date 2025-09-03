# CloudRun Auth Proxy

`cloudrun-auth-proxy` is a small Go service designed to serve a static frontend while acting as an IAM-aware proxy for a backend Cloud Run service. This avoids the need to configure an API Gateway and simplifies authentication handling.

```
+------------------+            +-------------------------+ 
|                  |  HTTPS     |                         |
|   Web Browser    |----------->|  Frontend (Proxy + FE)  |
|                  |            |    - serves static app  |
+------------------+            |    - injects JWT token  |
                                |                         |
                                +------------+------------+
                                             |
                                             |   (1) check BACKEND_TOKEN env
                                             |       OR fetch from Metadata Server
                                             v
                                +------------+------------+
                                |                         |
                                | Google Metadata Server  |
                                |   (IAM service account) |
                                +------------+------------+
                                             |
                                             |   (2) Returns ID Token for backend
                                             v
+------------------+            +------------+------------+
|                  |  HTTPS     |                         |
|  Cloud Run       |<-----------|   Frontend Proxy        |
|  Backend Service |   (3)      |   adds Authorization:   |
|                  |  with JWT  |   "Bearer <ID Token>"   |
+------------------+            +-------------------------+

```

## Use Case

* **Static Frontend**: Serves HTML, CSS, JS files from a directory.
* **Backend Proxy**: Routes API requests to a backend Cloud Run service.
* **IAM-Aware**: Automatically fetches and caches an identity token from the Cloud Run metadata server to authenticate requests to the backend.
* **Local Development**: Optionally override the backend token using `BACKEND_TOKEN` environment variable for testing.

## Environment Variables

* `PROXY_PATH` (required): The path to proxy API requests from (e.g. /api --> backend).
* `BACKEND_URL` (required): The full URL of the backend Cloud Run service.
* `BACKEND_PATH` (optional, default `/`): The path prefix to proxy API requests.
* `LISTEN_PORT` (optional, default `8080`): Port for the frontend server.
* `FILE_SERVE_DIR` (required): Directory containing frontend static files.
* `BACKEND_TOKEN` (optional): Token to override IAM token for local development.

## Running

```
docker build -t cloudrun-auth-proxy .
docker run -e PROXY_PATH=/api \
  -e BACKEND_URL=http://192.168.1.75:9999 \
  -e FILE_SERVE_DIR=/app/frontend \
  -p 8888:8080 cloudrun-auth-proxy
```

The service will serve the frontend files and proxy requests under `BACKEND_PATH` to the backend, attaching a valid IAM token automatically.

### Running in GCP

Make sure the frontend and backend services run under same service account with cloud run invoker role assigned.
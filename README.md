# Forum

## Run locally

1. Go to the project folder.
2. Install dependencies:
   ```bash
   go mod download
   ```
3. Start the app:
   ```bash
   go run .
   ```
4. Open:
   ```text
   http://localhost:8080
   ```

## Run with Docker

```bash
docker build -t forum .
docker run -p 8080:8080 forum
```

Open:
```text
http://localhost:8080
```

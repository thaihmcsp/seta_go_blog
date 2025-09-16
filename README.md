# Go Blog API (Postgres + Redis + Elasticsearch)

Simple, performance-minded Blog API:
- **Postgres** for storage (GIN index on `tags`)
- **Redis** cache-aside for `GET /posts/:id` (TTL 5m)
- **Elasticsearch** full-text search on `title` + `content`
- **No authentication**

## Quickstart

```bash
cp .env.example .env
make up
make migrate-up
make logs
```



# How To run 

1. run
```
go mod tidy
```

2. setup env
```
cp .env.example .env
```

3. Start services 
```
docker compose up -d --build
```


4. Run the migration
```
docker exec -i $(docker compose ps -q postgres) \
  psql -U postgres -d blog < migrations/0001_init.sql

```

5. check health
```
curl http://localhost:8080/health
```


6. Try the API
```
# Create (transaction: post + activity_log)
curl -X POST http://localhost:8080/v1/posts \
  -H 'Content-Type: application/json' \
  -d '{"title":"Hello","content":"Elasticsearch + Redis","tags":["go","search"]}'

# Get by ID (cache-aside: second call should be a cache hit)
curl http://localhost:8080/v1/posts/1
curl http://localhost:8080/v1/posts/1

# Update (invalidates Redis + re-indexes)
curl -X PUT http://localhost:8080/v1/posts/1 \
  -H 'Content-Type: application/json' \
  -d '{"title":"Hello (updated)","tags":["go","search","es"]}'

# Tag search (uses GIN index)
curl "http://localhost:8080/v1/posts/search-by-tag?tag=search"

# Full-text search (ES match on title/content)
curl "http://localhost:8080/v1/posts/search?q=Elasticsearch"

```
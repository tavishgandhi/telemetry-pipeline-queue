## **Step 1: Start the MySQL Database**

1. Open a terminal in the `gpu-mysql` folder.
2. Run:

```bash
docker-compose up -d
```

This will:

* Pull MySQL 8.0 Docker image.
* Create the database `gpu` with the user `mquser`.
* Execute the `init.sql` script and create tables.

3. Check logs (optional):

```bash
docker-compose logs -f
```

4. Connect to DB (optional):

```bash
docker exec -it gpu-mysql mysql -umquser -pmqpassword gpu
```

---

## **Step 2: Consumer Config Example**

Create `consumer_config.json`:

```json
{
  "mq_url": "http://localhost:8080",
  "callback_url": "http://localhost:9090/api/v1/telemetry",
  "db_url": "mquser:mqpassword@tcp(localhost:3306)/gpu",
  "port": ":9090"
}
```

This setup is fully self-contained: **one command `docker-compose up -d`** spins up MySQL with the correct schema.

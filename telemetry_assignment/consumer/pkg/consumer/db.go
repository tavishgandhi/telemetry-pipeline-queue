package consumer

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type DBService struct {
	DB *sql.DB
}

func NewDBService(dsn string) (*DBService, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &DBService{DB: db}, nil
}

// StoreBatch inserts telemetry messages into the DB
func (d *DBService) StoreBatch(messages []consumerMessage) error {
	tx, err := d.DB.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
		INSERT INTO telemetry
		(timestamp, metric_name, gpu_id, device, uuid, model_name, hostname,
		 container, pod, namespace, value, labels_raw, processed_timestamp)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, m := range messages {
		_, err := stmt.Exec(
			m.Payload.Timestamp, m.Payload.MetricName, m.Payload.GPUId, m.Payload.Device,
			m.Payload.UUID, m.Payload.ModelName, m.Payload.Hostname, m.Payload.Container,
			m.Payload.Pod, m.Payload.Namespace, m.Payload.Value, m.Payload.LabelsRaw,
			time.Now(), // processed_timestamp - when we processed it
		)
		if err != nil {
			log.Println("Failed to insert message:", err)
		}
	}

	return tx.Commit()
}

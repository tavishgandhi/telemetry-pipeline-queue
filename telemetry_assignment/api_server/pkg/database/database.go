package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/tavishgandhi/api_server/pkg/models"

	_ "github.com/go-sql-driver/mysql"
)

type Database struct {
	DB *sql.DB
}

func NewMySQLConnection(host, port, user, password, dbname string) (*Database, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", user, password, host, port, dbname)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}

	log.Println("Successfully connected to MySQL database")
	return &Database{DB: db}, nil
}

func (d *Database) GetAllGPUs() ([]models.GPU, error) {
	query := `
        SELECT 
            gpu_id, 
            device, 
            uuid, 
            model_name, 
            hostname, 
            MAX(processed_timestamp) as processed_timestamp
        FROM telemetry 
        GROUP BY gpu_id, device, uuid, model_name, hostname
        ORDER BY processed_timestamp DESC
    `

	rows, err := d.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query GPUs: %v", err)
	}
	defer rows.Close()

	var gpus []models.GPU
	for rows.Next() {
		var gpu models.GPU
		err := rows.Scan(
			&gpu.ID,
			&gpu.Device,
			&gpu.UUID,
			&gpu.ModelName,
			&gpu.Hostname,
			&gpu.ProcessedTimestamp,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan GPU row: %v", err)
		}
		gpus = append(gpus, gpu)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating GPU rows: %v", err)
	}

	return gpus, nil
}

func (d *Database) GetTelemetryByGPU(gpuID string, startTime, endTime *time.Time) ([]models.Telemetry, error) {
	query := `
        SELECT 
            id, timestamp, metric_name, gpu_id, device, uuid, model_name,
            hostname, container, pod, namespace, value, labels_raw, processed_timestamp
        FROM telemetry 
        WHERE gpu_id = ?
    `

	args := []interface{}{gpuID}

	if startTime != nil {
		query += " AND timestamp >= ?"
		args = append(args, startTime)
	}

	if endTime != nil {
		query += " AND timestamp <= ?"
		args = append(args, endTime)
	}

	query += " ORDER BY timestamp DESC"

	rows, err := d.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query telemetry for GPU %s: %v", gpuID, err)
	}
	defer rows.Close()

	var telemetry []models.Telemetry
	for rows.Next() {
		var t models.Telemetry
		err := rows.Scan(
			&t.ID,
			&t.Timestamp,
			&t.MetricName,
			&t.GpuID,
			&t.Device,
			&t.UUID,
			&t.ModelName,
			&t.Hostname,
			&t.Container,
			&t.Pod,
			&t.Namespace,
			&t.Value,
			&t.LabelsRaw,
			&t.ProcessedTimestamp,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan telemetry row: %v", err)
		}
		telemetry = append(telemetry, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating telemetry rows: %v", err)
	}

	return telemetry, nil
}

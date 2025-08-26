-- Use the GPU database
USE gpu;

-- Table to store telemetry messages
CREATE TABLE IF NOT EXISTS telemetry (
    id INT AUTO_INCREMENT PRIMARY KEY,
    timestamp DATETIME,
    metric_name VARCHAR(255),
    gpu_id VARCHAR(128),
    device VARCHAR(255),
    uuid VARCHAR(255),
    model_name VARCHAR(255),
    hostname VARCHAR(255),
    container VARCHAR(255),
    pod VARCHAR(255),
    namespace VARCHAR(255),
    value DOUBLE,
    labels_raw TEXT,
    processed_timestamp DATETIME,
    INDEX idx_timestamp (timestamp),
    INDEX idx_gpu_id (gpu_id),
    INDEX idx_hostname (hostname),
    INDEX idx_uuid (uuid)
);
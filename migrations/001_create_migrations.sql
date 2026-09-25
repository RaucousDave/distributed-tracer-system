CREATE TABLE spans(
    span_id TEXT NOT NULL,
    trace_id TEXT NOT NULL,
    parent_span_id TEXT,
    service_name TEXT NOT NULL,
    operation_name TEXT NOT NULL,
    start_time TIMESTAMPTZ  NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    duration_ms BIGINT NOT NULL,
    status TEXT NOT NULL CHECK(status IN('OK', 'ERROR', 'TIMEOUT')),
    error_message TEXT,
    http_method TEXT,
    http_status INT,
    PRIMARY KEY (span_id, start_time)
);

SELECT create_hypertable('spans', 'start_time');
CREATE INDEX ON spans (trace_id, start_time DESC);
CREATE INDEX ON spans (service_name, start_time DESC);
CREATE INDEX ON spans(status, start_time DESC)

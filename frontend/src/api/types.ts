export type TraceStatus = 'OK' | 'ERROR' | 'TIMEOUT';

export interface Trace {
  trace_id: string;
  root_service: string;
  total_duration: number;
  span_count: number;
  status: TraceStatus;
  started_at: string;
}

export interface Span {
  span_id: string;
  trace_id: string;
  parent_span_id: string | null;
  service_name: string;
  operation_name: string;
  start_time: string;
  end_time: string;
  duration_ms: number;
  status: TraceStatus;
  error_message: string;
  http_method: string;
  http_status: number;
}

export interface SpanNode extends Span {
  children: SpanNode[];
}

export interface TraceDetail {
  trace_id: string;
  root_service: string;
  total_duration: number;
  span_count: number;
  status: TraceStatus;
  started_at: string;
  spans: SpanNode[];
}

export interface Summary {
  total_traces: number;
  total_spans: number;
  avg_duration_ms: number;
  error_rate: number;
}

export interface ServiceSummary {
  service_name: string;
  service?: string;
  span_count: number;
  avg_duration_ms: number;
  error_count: number;
}

export interface HourStat {
  hour: string;
  error_count: number;
  time_count?: number;
}

export interface TracesResponse {
  total: number;
  traces: Trace[];
}

export interface TraceFilter {
  status?: string;
  service?: string;
  from?: string;
  to?: string;
  page?: number;
  limit?: number;
}

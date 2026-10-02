import axios from 'axios';
import type {
  HourStat,
  ServiceSummary,
  Summary,
  TraceDetail,
  TraceFilter,
  TracesResponse,
} from './types';

// Base URL can be overridden with VITE_API_URL for docker.
// Local dev defaults to the Query API. The Vite proxy also
// forwards /api to localhost:8080 when CORS is not enabled.
export const apiBase =
  import.meta.env.VITE_API_URL ?? 'http://localhost:8080/api/v1';

export const api = axios.create({
  baseURL: apiBase,
  timeout: 10000,
  headers: { 'Content-Type': 'application/json' },
});

export async function fetchTraces(filter: TraceFilter): Promise<TracesResponse> {
  const params: Record<string, string | number> = {};
  if (filter.status) params.status = filter.status;
  if (filter.service) params.service = filter.service;
  if (filter.from) params.from = filter.from;
  if (filter.to) params.to = filter.to;
  params.page = filter.page ?? 1;
  params.limit = filter.limit ?? 20;
  const { data } = await api.get<TracesResponse>('/traces', { params });
  return { total: data.total ?? 0, traces: data.traces ?? [] };
}

export async function fetchTraceDetail(id: string): Promise<TraceDetail> {
  const { data } = await api.get<TraceDetail>(`/traces/${id}`);
  return { ...data, spans: data.spans ?? [] };
}

export async function fetchSummary(): Promise<Summary> {
  const { data } = await api.get<Summary>('/stats/summary');
  return data;
}

function serviceNameOf(s: ServiceSummary): string {
  return s.service_name ?? s.service ?? 'unknown';
}

export async function fetchServices(): Promise<ServiceSummary[]> {
  const { data } = await api.get<ServiceSummary[]>('/stats/service');
  const list = Array.isArray(data) ? data : [];
  return list
    .map((s) => ({ ...s, service_name: serviceNameOf(s) }))
    .sort((a, b) => b.avg_duration_ms - a.avg_duration_ms);
}

function errorCountOf(h: HourStat): number {
  return h.error_count ?? h.time_count ?? 0;
}

export async function fetchErrors(): Promise<HourStat[]> {
  const { data } = await api.get<HourStat[]>('/stats/errors');
  const list = Array.isArray(data) ? data : [];
  return list
    .map((h) => ({ hour: h.hour, error_count: errorCountOf(h) }))
    .sort((a, b) => a.hour.localeCompare(b.hour));
}

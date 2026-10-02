import { useQuery } from '@tanstack/react-query';
import {
  fetchErrors,
  fetchServices,
  fetchSummary,
  fetchTraceDetail,
  fetchTraces,
} from './client';
import type { TraceFilter } from './types';

// All server state flows through TanStack Query. No manual
// useEffect fetching in pages. staleTime keeps the dashboard
// snappy while refetchInterval on lists picks up new transfers.

export function useTraces(filter: TraceFilter) {
  return useQuery({
    queryKey: ['traces', filter],
    queryFn: () => fetchTraces(filter),
    staleTime: 10_000,
    retry: 1,
  });
}

export function useTraceDetail(id: string | undefined) {
  return useQuery({
    queryKey: ['trace', id],
    queryFn: () => fetchTraceDetail(id as string),
    enabled: Boolean(id),
    staleTime: 30_000,
    retry: 1,
  });
}

export function useSummary() {
  return useQuery({
    queryKey: ['stats', 'summary'],
    queryFn: fetchSummary,
    staleTime: 15_000,
    retry: 1,
  });
}

export function useServices() {
  return useQuery({
    queryKey: ['stats', 'services'],
    queryFn: fetchServices,
    staleTime: 15_000,
    retry: 1,
  });
}

export function useErrors() {
  return useQuery({
    queryKey: ['stats', 'errors'],
    queryFn: fetchErrors,
    staleTime: 30_000,
    retry: 1,
  });
}

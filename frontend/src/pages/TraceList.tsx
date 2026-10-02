import { useMemo } from 'react';
import { useSearchParams } from 'react-router-dom';
import { useTraces } from '../api/queries';
import type { TraceFilter } from '../api/types';
import Filters from '../components/Filters';
import { SkeletonRow } from '../components/Skeleton';
import TraceTable from '../components/TraceTable';

const PAGE_SIZE = 20;

function filterFromParams(params: URLSearchParams): TraceFilter {
  return {
    status: params.get('status') || undefined,
    service: params.get('service') || undefined,
    from: params.get('from') || undefined,
    to: params.get('to') || undefined,
    page: Number(params.get('page') ?? 1) || 1,
    limit: PAGE_SIZE,
  };
}

// Trace list with URL bound filters and pagination.
// Refresh keeps filters because they live in search params.
export default function TraceList() {
  const [params, setParams] = useSearchParams();
  const filter = useMemo(() => filterFromParams(params), [params]);
  const traces = useTraces(filter);

  const total = traces.data?.total ?? 0;
  const pages = Math.max(1, Math.ceil(total / PAGE_SIZE));

  const update = (next: TraceFilter) => {
    const p = new URLSearchParams();
    if (next.status) p.set('status', next.status);
    if (next.service) p.set('service', next.service);
    if (next.from) p.set('from', next.from);
    if (next.to) p.set('to', next.to);
    p.set('page', String(next.page ?? 1));
    setParams(p);
  };

  return (
    <section aria-label="Trace list">
      <p className="eyebrow">Search traces</p>
      <h1 className="page-title">Find the slow <span className="lime-chip">transfer</span></h1>
      <p className="lede">Filter by status, root service and time. Open a row for the waterfall.</p>

      <Filters filter={filter} onChange={update} onReset={() => setParams({})} />

      {traces.isPending ? (
        <div className="skel-stack" role="status" aria-label="Loading traces">
          <SkeletonRow /><SkeletonRow /><SkeletonRow /><SkeletonRow /><SkeletonRow />
        </div>
      ) : null}
      {traces.isError ? (
        <p className="error" role="alert">
          Trace list failed to load. Check the query API, then{' '}
          <button type="button" className="btn-ghost" onClick={() => traces.refetch()}>retry</button>
        </p>
      ) : null}
      {traces.data ? <TraceTable traces={traces.data.traces} /> : null}

      <div className="pager">
        <button
          type="button"
          className="btn-ghost"
          disabled={(filter.page ?? 1) <= 1}
          onClick={() => update({ ...filter, page: (filter.page ?? 1) - 1 })}
        >
          Previous
        </button>
        <span className="muted">Page {filter.page ?? 1} of {pages} · {total} total</span>
        <button
          type="button"
          className="btn-ghost"
          disabled={(filter.page ?? 1) >= pages}
          onClick={() => update({ ...filter, page: (filter.page ?? 1) + 1 })}
        >
          Next
        </button>
      </div>
    </section>
  );
}

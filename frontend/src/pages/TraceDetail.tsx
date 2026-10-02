import { useMemo, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { useTraceDetail } from '../api/queries';
import type { SpanNode } from '../api/types';
import { SkeletonRow } from '../components/Skeleton';
import SpanDetail from '../components/SpanDetail';
import StatusBadge from '../components/StatusBadge';
import WaterfallChart from '../components/WaterfallChart';

function findNode(forest: SpanNode[], id: string): SpanNode | null {
  for (const n of forest) {
    if (n.span_id === id) return n;
    const child = findNode(n.children, id);
    if (child) return child;
  }
  return null;
}

// Trace detail with waterfall and span inspector.
export default function TraceDetail() {
  const { traceId } = useParams();
  const detail = useTraceDetail(traceId);
  const [selectedId, setSelectedId] = useState<string | undefined>(undefined);

  const selected = useMemo(
    () => (selectedId && detail.data ? findNode(detail.data.spans, selectedId) : null),
    [selectedId, detail.data],
  );

  return (
    <section aria-label="Trace detail">
      <p className="eyebrow"><Link className="link" to="/traces">Traces</Link> / detail</p>
      <h1 className="page-title mono">{traceId}</h1>

      {detail.isPending ? (
        <div className="skel-stack" role="status" aria-label="Loading trace">
          <SkeletonRow /><SkeletonRow /><SkeletonRow /><SkeletonRow /><SkeletonRow /><SkeletonRow />
        </div>
      ) : null}
      {detail.isError ? (
        <p className="error" role="alert">
          Trace failed to load. It may not exist, or the API is down.{' '}
          <button type="button" className="btn-ghost" onClick={() => detail.refetch()}>retry</button>
        </p>
      ) : null}

      {detail.data ? (
        <>
          <div className="detail-meta">
            <span>Root <strong className="mono">{detail.data.root_service}</strong></span>
            <span>Total <strong className="num">{detail.data.total_duration} ms</strong></span>
            <span>Spans <strong className="num">{detail.data.span_count}</strong></span>
            <StatusBadge status={detail.data.status} />
          </div>
          <div className="twocol">
            <div className="card">
              <h2>Waterfall</h2>
              <p className="muted">Bar position is relative to trace start. Select a row for details.</p>
              <WaterfallChart forest={detail.data.spans} selectedId={selectedId} onSelect={setSelectedId} />
            </div>
            <div className="card">
              <h2>Span detail</h2>
              <SpanDetail node={selected} />
            </div>
          </div>
        </>
      ) : null}
    </section>
  );
}

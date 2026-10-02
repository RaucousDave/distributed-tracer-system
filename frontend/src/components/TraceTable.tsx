import { Link } from 'react-router-dom';
import type { Trace } from '../api/types';
import StatusBadge from './StatusBadge';

function shortId(id: string) {
  return id.length > 8 ? `${id.slice(0, 8)}` : id;
}

function formatTime(iso: string) {
  const d = new Date(iso);
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString();
}

// Trace table. Trace id links to detail. Unknown roots get a muted
// badge since they mark partial traces without a gateway span.
export default function TraceTable({ traces }: { traces: Trace[] }) {
  if (traces.length === 0) {
    return <p className="muted">No traces match these filters. Fire a transfer or widen the range.</p>;
  }
  return (
    <div className="tablewrap" role="region" aria-label="Trace list" tabIndex={0}>
      <table className="table">
        <thead>
          <tr>
            <th scope="col">Trace</th>
            <th scope="col">Root</th>
            <th scope="col">Duration</th>
            <th scope="col">Spans</th>
            <th scope="col">Status</th>
            <th scope="col">Started</th>
          </tr>
        </thead>
        <tbody>
          {traces.map((t) => (
            <tr key={t.trace_id}>
              <td>
                <Link className="mono link" to={`/traces/${t.trace_id}`} title={t.trace_id}>
                  {shortId(t.trace_id)}
                </Link>
              </td>
              <td>
                {t.root_service === 'unknown' ? (
                  <span className="badge badge-dim">unknown</span>
                ) : (
                  <span className="mono">{t.root_service}</span>
                )}
              </td>
              <td className="num">{t.total_duration} ms</td>
              <td className="num">{t.span_count}</td>
              <td><StatusBadge status={t.status} /></td>
              <td className="muted">{formatTime(t.started_at)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

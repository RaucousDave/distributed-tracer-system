import type { ServiceSummary } from '../api/types';

// Slowest services list. Bars scale against the slowest service so
// transaction-service reads as the clear leader. Includes error
// counts so slowness and failure are visible together.
export default function ServiceBars({ services }: { services: ServiceSummary[] }) {
  if (services.length === 0) {
    return <p className="muted">No service data yet. Fire a transfer first.</p>;
  }
  const max = Math.max(...services.map((s) => s.avg_duration_ms), 1);
  return (
    <ol className="servicebars">
      {services.map((s) => (
        <li key={s.service_name} className="servicebar-row">
          <div className="servicebar-top">
            <span className="mono">{s.service_name}</span>
            <span className="muted">
              {s.avg_duration_ms} ms avg · {s.span_count} spans · {s.error_count} errors
            </span>
          </div>
          <div className="bar-track" role="img" aria-label={`${s.service_name} averages ${s.avg_duration_ms} milliseconds`}>
            <div
              className="bar-fill"
              style={{ width: `${Math.max(4, Math.round((s.avg_duration_ms / max) * 100))}%` }}
            />
          </div>
        </li>
      ))}
    </ol>
  );
}

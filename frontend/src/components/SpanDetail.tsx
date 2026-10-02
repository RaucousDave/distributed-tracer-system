import type { SpanNode } from '../api/types';
import StatusBadge from './StatusBadge';

// Span detail panel shown when a waterfall row is selected.
export default function SpanDetail({ node }: { node: SpanNode | null }) {
  if (!node) {
    return <p className="muted">Select a span in the waterfall to see details.</p>;
  }
  return (
    <dl className="spandetail">
      <div><dt>Span</dt><dd className="mono">{node.span_id}</dd></div>
      <div><dt>Service</dt><dd className="mono">{node.service_name}</dd></div>
      <div><dt>Operation</dt><dd className="mono">{node.operation_name}</dd></div>
      <div><dt>Status</dt><dd><StatusBadge status={node.status} /></dd></div>
      <div><dt>Duration</dt><dd className="num">{node.duration_ms} ms</dd></div>
      <div><dt>Start</dt><dd className="mono">{node.start_time}</dd></div>
      <div><dt>End</dt><dd className="mono">{node.end_time}</dd></div>
      {node.error_message ? <div><dt>Error</dt><dd className="mono">{node.error_message}</dd></div> : null}
      {node.http_method ? <div><dt>HTTP</dt><dd className="mono">{node.http_method} {node.http_status}</dd></div> : null}
    </dl>
  );
}

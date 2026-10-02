import type { TraceStatus } from '../api/types';

// Status pill. Color carries meaning plus text, so color alone is not required.
export default function StatusBadge({ status }: { status: TraceStatus }) {
  const tone = status === 'OK' ? 'ok' : status === 'ERROR' ? 'err' : 'warn';
  return <span className={`badge badge-${tone}`}>{status}</span>;
}

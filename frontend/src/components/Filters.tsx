import type { TraceFilter } from '../api/types';

const SERVICES = ['', 'api-gateway', 'auth-service', 'account-service', 'transaction-service', 'notification-service'];
const STATUSES = ['', 'OK', 'ERROR', 'TIMEOUT'];

// Filter bar bound to URL search params by the parent page.
// Native selects and datetime inputs keep keyboard support free.
export default function Filters({
  filter,
  onChange,
  onReset,
}: {
  filter: TraceFilter;
  onChange: (next: TraceFilter) => void;
  onReset: () => void;
}) {
  return (
    <form
      className="filters"
      onSubmit={(e) => e.preventDefault()}
      aria-label="Trace filters"
    >
      <label className="field">
        <span>Status</span>
        <select
          value={filter.status ?? ''}
          onChange={(e) => onChange({ ...filter, status: e.target.value || undefined, page: 1 })}
        >
          {STATUSES.map((s) => (
            <option key={s} value={s}>{s === '' ? 'Any status' : s}</option>
          ))}
        </select>
      </label>
      <label className="field">
        <span>Root service</span>
        <select
          value={filter.service ?? ''}
          onChange={(e) => onChange({ ...filter, service: e.target.value || undefined, page: 1 })}
        >
          {SERVICES.map((s) => (
            <option key={s} value={s}>{s === '' ? 'Any service' : s}</option>
          ))}
        </select>
      </label>
      <label className="field">
        <span>From</span>
        <input
          type="datetime-local"
          value={filter.from ?? ''}
          onChange={(e) => onChange({ ...filter, from: e.target.value || undefined, page: 1 })}
        />
      </label>
      <label className="field">
        <span>To</span>
        <input
          type="datetime-local"
          value={filter.to ?? ''}
          onChange={(e) => onChange({ ...filter, to: e.target.value || undefined, page: 1 })}
        />
      </label>
      <div className="filters-actions">
        <button type="button" className="btn-ghost" onClick={onReset}>Reset</button>
      </div>
    </form>
  );
}

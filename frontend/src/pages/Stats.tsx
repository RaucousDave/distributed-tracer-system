import { useErrors, useServices, useSummary } from '../api/queries';
import ErrorsChart from '../components/ErrorsChart';
import ServiceBars from '../components/ServiceBars';
import { SkeletonCard } from '../components/Skeleton';
import StatCard from '../components/StatCard';

function formatRate(rate: number) {
  // Backend sends percent as int (8 means 8 percent).
  // Accept 0-1 decimals too in case the contract changes.
  const pct = rate <= 1 && rate > 0 ? rate * 100 : rate;
  return `${Number(pct.toFixed(2))} %`;
}

// Stats home. Four cards plus slowest services plus hourly errors.
// All data comes from TanStack Query hooks, no manual fetching.
export default function Stats() {
  const summary = useSummary();
  const services = useServices();
  const errors = useErrors();
  const loading = summary.isPending || services.isPending || errors.isPending;
  const failed = summary.isError || services.isError || errors.isError;

  return (
    <section aria-label="System stats">
      <p className="eyebrow">Observability home</p>
      <h1 className="hero-title">
        Every transfer, <span className="lime-chip">traced</span> end to end
      </h1>
      <p className="lede">
        Fire a transfer on the gateway, then watch auth, account, transaction and
        notification spans land here with timings and failures attached.
      </p>

      {loading ? (
        <div className="statgrid" role="status" aria-label="Loading stats">
          <SkeletonCard /><SkeletonCard /><SkeletonCard /><SkeletonCard />
        </div>
      ) : null}
      {failed ? (
        <p className="error" role="alert">
          Stats failed to load. Check the query API on port 8080, then{' '}
          <button type="button" className="btn-ghost" onClick={() => { summary.refetch(); services.refetch(); errors.refetch(); }}>
            retry
          </button>
        </p>
      ) : null}

      {summary.data ? (
        <div className="statgrid">
          <StatCard label="Total traces" value={summary.data.total_traces.toLocaleString()} hint="Distinct trace ids" delay={0} />
          <StatCard label="Avg duration" value={`${summary.data.avg_duration_ms} ms`} hint="Mean span duration" delay={60} />
          <StatCard label="Error rate" value={formatRate(summary.data.error_rate)} hint="Error spans share" delay={120} />
          <StatCard label="Total spans" value={summary.data.total_spans.toLocaleString()} hint="Rows in spans table" delay={180} />
        </div>
      ) : null}

      <div className="twocol">
        <div className="card">
          <h2>Slowest services</h2>
          <p className="muted">Average span time. Transaction should lead by design.</p>
          {services.data ? <ServiceBars services={services.data} /> : null}
        </div>
        <div className="card">
          <h2>Errors by hour</h2>
          <p className="muted">Hours with no errors are omitted by the API.</p>
          {errors.data ? <ErrorsChart hours={errors.data} /> : null}
        </div>
      </div>
    </section>
  );
}

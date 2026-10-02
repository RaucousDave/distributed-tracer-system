// Summary card for the stats row. Value leads through size and weight,
// label is demoted. Tabular numbers stop layout shift on refresh.
// Optional delay staggers the entrance when cards load together.
export default function StatCard({
  label,
  value,
  hint,
  delay = 0,
}: {
  label: string;
  value: string;
  hint?: string;
  delay?: number;
}) {
  return (
    <div className="statcard enter" style={{ animationDelay: `${delay}ms` }}>
      <p className="stat-label">{label}</p>
      <p className="stat-value">{value}</p>
      {hint ? <p className="stat-hint">{hint}</p> : null}
    </div>
  );
}

import type { HourStat } from "../api/types";

// Hourly error columns. Missing hours are gaps, not zeros, because
// the API only returns hours that contain errors.
export default function ErrorsChart({ hours }: { hours: HourStat[] }) {
  if (hours.length === 0) {
    return (
      <p className="muted">
        No errors recorded in this window. That is good news.
      </p>
    );
  }
  const max = Math.max(...hours.map((h) => h.error_count), 1);
  return (
    <div className="errors">
      {hours.map((h) => (
        <div
          key={h.hour}
          className="error-col"
          title={`${h.hour}: ${h.error_count} errors`}
        >
          <div className="error-track">
            <div
              className="error-fill"
              style={{
                height: `${Math.max(6, Math.round((h.error_count / max) * 100))}%`,
              }}
            />
          </div>
          <p className="error-hour mono">
            {new Date(h.hour).toLocaleString([], {
              month: "short",
              day: "numeric",
              hour: "2-digit",
              minute: "2-digit",
            })}
          </p>
          <p className="error-count">{h.error_count}</p>
        </div>
      ))}
    </div>
  );
}

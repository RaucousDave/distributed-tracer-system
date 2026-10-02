// Static skeleton blocks matching the shape of what loads.
// No animation by design: they hold layout, then swap for content.
export function SkeletonCard() {
  return (
    <div className="skel-card" aria-hidden="true">
      <span className="skel-line short" />
      <span className="skel-line" />
    </div>
  );
}

export function SkeletonRow() {
  return <div className="skel-row" aria-hidden="true" />;
}

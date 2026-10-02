import { useMemo, useState } from 'react';
import type { SpanNode } from '../api/types';

interface Row {
  node: SpanNode;
  depth: number;
  // guides[k] is true when the ancestor at depth k has a following
  // sibling, so a vertical line must continue through this row.
  guides: boolean[];
  isLast: boolean;
}

function orderByStart(nodes: SpanNode[]): SpanNode[] {
  return [...nodes].sort(
    (a, b) => new Date(a.start_time).getTime() - new Date(b.start_time).getTime(),
  );
}

function flatten(forest: SpanNode[]): Row[] {
  const rows: Row[] = [];
  const walk = (nodes: SpanNode[], depth: number, parentGuides: boolean[]) => {
    const ordered = orderByStart(nodes);
    ordered.forEach((n, i) => {
      const isLast = i === ordered.length - 1;
      rows.push({ node: n, depth, guides: parentGuides, isLast });
      if (n.children.length > 0) {
        // Children inherit this level: line continues unless we are last.
        walk(n.children, depth + 1, [...parentGuides, !isLast]);
      }
    });
  };
  walk(orderByStart(forest), 0, []);
  return rows;
}

export const SERVICE_COLORS: Record<string, string> = {
  'api-gateway': '#c2ef4e',
  'auth-service': '#6a5fc1',
  'account-service': '#fa7faa',
  'transaction-service': '#ffffff',
  'notification-service': '#79628c',
};

function colorFor(service: string) {
  return SERVICE_COLORS[service] ?? '#bdb8c0';
}

function formatMs(ms: number) {
  return `${Math.round(ms)} ms`;
}

// Waterfall of the trace forest. One row per span in depth first
// order. Bar position is relative to the earliest span start, width
// relative to total trace time. Handles partial forests with
// several roots, not just the healthy single root case.
//
// The ruler on top is the whole tree line: full trace extent with
// ticks at 0, 25, 50, 75 and 100 percent. Guide rails on the left
// connect each child to its parent, so hierarchy reads without
// relying on indent alone.
export default function WaterfallChart({
  forest,
  selectedId,
  onSelect,
}: {
  forest: SpanNode[];
  selectedId?: string;
  onSelect: (id: string) => void;
}) {
  const rows = useMemo(() => flatten(forest), [forest]);
  const [hovered, setHovered] = useState<string | null>(null);

  const bounds = useMemo(() => {
    const starts = rows.map((r) => new Date(r.node.start_time).getTime()).filter((n) => !Number.isNaN(n));
    const ends = rows.map((r) => new Date(r.node.end_time).getTime()).filter((n) => !Number.isNaN(n));
    const min = starts.length > 0 ? Math.min(...starts) : 0;
    const max = ends.length > 0 ? Math.max(...ends) : 1;
    return { min, total: Math.max(1, max - min) };
  }, [rows]);

  const ticks = useMemo(() => {
    const total = bounds.total;
    return [0, 0.25, 0.5, 0.75, 1].map((f) => ({ frac: f, label: formatMs(total * f) }));
  }, [bounds.total]);

  if (rows.length === 0) {
    return <p className="muted">This trace has no spans to draw.</p>;
  }

  return (
    <div className="waterfall" role="list" aria-label="Span waterfall">
      <div className="wf-ruler" aria-hidden="true">
        <span className="wf-ruler-gutter">trace total {formatMs(bounds.total)}</span>
        <span className="wf-ruler-track">
          <span className="wf-ruler-line" />
          {ticks.map((t) => (
            <span key={t.frac} className="wf-tick" style={{ left: `${t.frac * 100}%` }}>
              <span className="wf-tick-mark" />
              <span className="wf-tick-label">{t.label}</span>
            </span>
          ))}
        </span>
        <span className="wf-ruler-dur" />
      </div>
      {rows.map(({ node, depth, guides, isLast }, i) => {
        const start = new Date(node.start_time).getTime();
        const end = new Date(node.end_time).getTime();
        const left = Number.isNaN(start) ? 0 : Math.max(0, ((start - bounds.min) / bounds.total) * 100);
        const width = Number.isNaN(start) || Number.isNaN(end)
          ? 4
          : Math.max(2, ((end - start) / bounds.total) * 100);
        const active = selectedId === node.span_id || hovered === node.span_id;
        return (
          <button
            key={node.span_id}
            role="listitem"
            type="button"
            className={`wf-row enter${active ? ' active' : ''}${node.status === 'ERROR' ? ' is-error' : ''}`}
            style={{ animationDelay: `${Math.min(i, 10) * 40}ms` }}
            onClick={() => onSelect(node.span_id)}
            onMouseEnter={() => setHovered(node.span_id)}
            onMouseLeave={() => setHovered(null)}
            aria-label={`${node.service_name} ${node.operation_name}, ${node.duration_ms} milliseconds`}
          >
            <span className="wf-tree" aria-hidden="true">
              {guides.map((continues, i) => (
                <span key={i} className={`wf-guide${continues ? ' on' : ''}`} />
              ))}
              {depth > 0 ? (
                <span className={`wf-branch${isLast ? ' last' : ''}`} />
              ) : null}
            </span>
            <span className="wf-label mono">{node.service_name}</span>
            <span className="wf-track">
              <span
                className="wf-bar"
                style={{ left: `${left}%`, width: `${width}%`, background: colorFor(node.service_name) }}
              />
            </span>
            <span className="wf-dur num">{node.duration_ms} ms</span>
          </button>
        );
      })}
    </div>
  );
}

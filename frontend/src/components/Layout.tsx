import { Link, NavLink } from 'react-router-dom';
import { apiBase } from '../api/client';

// Top navigation. Single primary action links to traces.
// Health dot pings the traces endpoint lightly via fetch.
export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <div className="shell">
      <a className="skip" href="#main">Skip to content</a>
      <header className="topbar">
        <Link className="brand" to="/">
          <span className="brand-mark" aria-hidden="true">S</span>
          <span className="brand-name">Sentri Traces</span>
          <span className="brand-tag">banking demo</span>
        </Link>
        <nav aria-label="Primary">
          <NavLink to="/" end className={({ isActive }: { isActive: boolean }) => (isActive ? 'navlink active' : 'navlink')}>
            Stats
          </NavLink>
          <NavLink to="/traces" className={({ isActive }: { isActive: boolean }) => (isActive ? 'navlink active' : 'navlink')}>
            Traces
          </NavLink>
        </nav>
        <span className="api-hint" title={apiBase}>
          API {apiBase.replace('http://', '')}
        </span>
      </header>
      <main id="main" className="main">{children}</main>
      <footer className="footer">
        <svg className="squiggle" viewBox="0 0 600 12" aria-hidden="true" preserveAspectRatio="none">
          <path d="M0 6 Q 15 0 30 6 T 60 6 T 90 6 T 120 6 T 150 6 T 180 6 T 210 6 T 240 6 T 270 6 T 300 6 T 330 6 T 360 6 T 390 6 T 420 6 T 450 6 T 480 6 T 510 6 T 540 6 T 570 6 T 600 6" fill="none" stroke="#c2ef4e" strokeWidth="3" strokeLinecap="round" />
        </svg>
        <p>Tracing dashboard for the banking transfer demo. Fire a transfer, then watch it land here.</p>
      </footer>
    </div>
  );
}

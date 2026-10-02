import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { BrowserRouter, Route, Routes } from 'react-router-dom';
import Layout from './components/Layout';
import Stats from './pages/Stats';
import TraceDetail from './pages/TraceDetail';
import TraceList from './pages/TraceList';

// Single QueryClient for the app. All pages read server state
// through TanStack Query hooks, so caching and retries are shared.
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 10_000,
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
});

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <Layout>
          <Routes>
            <Route path="/" element={<Stats />} />
            <Route path="/traces" element={<TraceList />} />
            <Route path="/traces/:traceId" element={<TraceDetail />} />
            <Route path="*" element={<p className="error">Page not found. Use the nav above.</p>} />
          </Routes>
        </Layout>
      </BrowserRouter>
    </QueryClientProvider>
  );
}

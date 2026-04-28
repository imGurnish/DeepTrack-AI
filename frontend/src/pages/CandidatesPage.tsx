import { useState, useMemo } from 'react';
import { useNavigate } from 'react-router-dom';
import { mockCandidates, statusColors, platformColors, timeAgo } from '../data/mockData';

export default function CandidatesPage() {
  const navigate = useNavigate();
  const [platformFilter, setPlatformFilter] = useState('all');
  const [statusFilter, setStatusFilter] = useState('all');
  const [search, setSearch] = useState('');

  const filtered = useMemo(() => {
    return mockCandidates.filter((c) => {
      if (platformFilter !== 'all' && c.platform !== platformFilter) return false;
      if (statusFilter !== 'all' && c.status !== statusFilter) return false;
      if (search) {
        const q = search.toLowerCase();
        return c.title.toLowerCase().includes(q) || c.account.toLowerCase().includes(q) || c.keywords.some((k) => k.toLowerCase().includes(q));
      }
      return true;
    });
  }, [platformFilter, statusFilter, search]);

  const selectClass = "bg-white/5 border border-white/10 text-gray-300 text-sm rounded-xl px-4 py-2.5 focus:outline-none focus:border-indigo-500/50 focus:ring-1 focus:ring-indigo-500/30 appearance-none cursor-pointer transition-colors";

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="animate-fade-in">
        <h1 className="text-3xl font-bold text-white mb-1">Candidates</h1>
        <p className="text-gray-500 text-sm">Media discovered by crawlers across monitored platforms</p>
      </div>

      {/* Filters */}
      <div className="glass-card p-4 flex flex-wrap items-center gap-3 animate-fade-in" style={{ animationDelay: '100ms' }}>
        <div className="relative">
          <select id="platform-filter" value={platformFilter} onChange={(e) => setPlatformFilter(e.target.value)} className={selectClass}>
            <option value="all">All Platforms</option>
            <option value="google">Google</option>
            <option value="telegram">Telegram</option>
            <option value="instagram">Instagram</option>
          </select>
        </div>
        <div className="relative">
          <select id="status-filter" value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)} className={selectClass}>
            <option value="all">All Statuses</option>
            <option value="new">New</option>
            <option value="processing">Processing</option>
            <option value="matched">Matched</option>
            <option value="dismissed">Dismissed</option>
          </select>
        </div>
        <div className="flex-1 min-w-[200px]">
          <input
            id="search-input"
            type="text"
            placeholder="Search by title, account, or keyword…"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className="w-full bg-white/5 border border-white/10 text-white text-sm rounded-xl px-4 py-2.5 placeholder-gray-600 focus:outline-none focus:border-indigo-500/50 focus:ring-1 focus:ring-indigo-500/30 transition-colors"
          />
        </div>
        <div className="text-gray-500 text-sm">{filtered.length} results</div>
      </div>

      {/* Table */}
      <div className="glass-card overflow-hidden animate-fade-in" style={{ animationDelay: '200ms' }}>
        <div className="overflow-x-auto">
          <table className="data-table">
            <thead>
              <tr>
                <th>Title</th>
                <th>Platform</th>
                <th>Account</th>
                <th>Status</th>
                <th>Keywords</th>
                <th>Crawled</th>
              </tr>
            </thead>
            <tbody>
              {filtered.map((c) => {
                const sColors = statusColors[c.status];
                const pColors = platformColors[c.platform];
                return (
                  <tr key={c.id} className="clickable" onClick={() => navigate(`/candidates/${c.id}`)}>
                    <td>
                      <p className="text-white text-sm font-medium truncate max-w-[280px]">{c.title}</p>
                      <p className="text-gray-600 text-xs truncate max-w-[280px]">{c.source_url}</p>
                    </td>
                    <td>
                      <span className={`status-badge ${pColors.bg} ${pColors.text} ${pColors.border}`}>{c.platform}</span>
                    </td>
                    <td className="text-gray-300 text-sm">{c.account}</td>
                    <td>
                      <span className={`status-badge ${sColors.bg} ${sColors.text} ${sColors.border}`}>
                        <span className={`w-1.5 h-1.5 rounded-full ${sColors.dot}`} />
                        {c.status}
                      </span>
                    </td>
                    <td>
                      <div className="flex flex-wrap gap-1 max-w-[180px]">
                        {c.keywords.slice(0, 2).map((k) => (
                          <span key={k} className="text-xs px-2 py-0.5 rounded-md bg-white/5 text-gray-400">{k}</span>
                        ))}
                        {c.keywords.length > 2 && <span className="text-xs text-gray-600">+{c.keywords.length - 2}</span>}
                      </div>
                    </td>
                    <td className="text-gray-500 text-xs whitespace-nowrap">{timeAgo(c.crawled_at)}</td>
                  </tr>
                );
              })}
              {filtered.length === 0 && (
                <tr>
                  <td colSpan={6} className="text-center py-12">
                    <p className="text-gray-500 text-sm">No candidates match your filters</p>
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}

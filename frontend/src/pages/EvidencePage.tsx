import { useState, useMemo } from 'react';
import { mockEvidence, evidenceStatusColors, formatDateTime, timeAgo } from '../data/mockData';

export default function EvidencePage() {
  const [confidenceFilter, setConfidenceFilter] = useState('all');
  const [statusFilter, setStatusFilter] = useState('all');

  const filtered = useMemo(() => {
    return mockEvidence.filter((e) => {
      if (confidenceFilter !== 'all' && e.confidence_level !== confidenceFilter) return false;
      if (statusFilter !== 'all' && e.status !== statusFilter) return false;
      return true;
    });
  }, [confidenceFilter, statusFilter]);

  const selectClass = "bg-white/5 border border-white/10 text-gray-300 text-sm rounded-xl px-4 py-2.5 focus:outline-none focus:border-indigo-500/50 focus:ring-1 focus:ring-indigo-500/30 appearance-none cursor-pointer transition-colors";

  const getScoreColor = (score: number) => score >= 90 ? 'text-red-400' : score >= 70 ? 'text-amber-400' : 'text-emerald-400';
  const getScoreBarColor = (score: number) => score >= 90 ? 'bg-red-500' : score >= 70 ? 'bg-amber-500' : 'bg-emerald-500';

  return (
    <div className="space-y-6">
      <div className="animate-fade-in">
        <h1 className="text-3xl font-bold text-white mb-1">Evidence & Cases</h1>
        <p className="text-gray-500 text-sm">Flagged infringements requiring review and enforcement</p>
      </div>

      {/* Summary cards */}
      <div className="grid grid-cols-2 sm:grid-cols-4 gap-4 animate-fade-in" style={{ animationDelay: '100ms' }}>
        {[
          { label: 'New', count: mockEvidence.filter((e) => e.status === 'NEW').length, color: 'text-emerald-400', bg: 'bg-emerald-500/10' },
          { label: 'Needs Review', count: mockEvidence.filter((e) => e.status === 'NEEDS_REVIEW').length, color: 'text-amber-400', bg: 'bg-amber-500/10' },
          { label: 'Confirmed', count: mockEvidence.filter((e) => e.status === 'CONFIRMED').length, color: 'text-red-400', bg: 'bg-red-500/10' },
          { label: 'Actioned', count: mockEvidence.filter((e) => e.status === 'ACTIONED').length, color: 'text-indigo-400', bg: 'bg-indigo-500/10' },
        ].map((s) => (
          <div key={s.label} className="glass-card p-4">
            <p className="text-gray-500 text-xs mb-1">{s.label}</p>
            <p className={`text-2xl font-bold ${s.color}`}>{s.count}</p>
          </div>
        ))}
      </div>

      {/* Filters */}
      <div className="glass-card p-4 flex flex-wrap items-center gap-3 animate-fade-in" style={{ animationDelay: '200ms' }}>
        <select id="confidence-filter" value={confidenceFilter} onChange={(e) => setConfidenceFilter(e.target.value)} className={selectClass}>
          <option value="all">All Confidence</option>
          <option value="HIGH">High (90+)</option>
          <option value="MEDIUM">Medium (70-90)</option>
          <option value="LOW">Low (&lt;70)</option>
        </select>
        <select id="evidence-status-filter" value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)} className={selectClass}>
          <option value="all">All Statuses</option>
          <option value="NEW">New</option>
          <option value="NEEDS_REVIEW">Needs Review</option>
          <option value="CONFIRMED">Confirmed</option>
          <option value="REJECTED">Rejected</option>
          <option value="ACTIONED">Actioned</option>
        </select>
        <div className="text-gray-500 text-sm ml-auto">{filtered.length} cases</div>
      </div>

      {/* Evidence Cards */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
        {filtered.map((e, i) => {
          const sColors = evidenceStatusColors[e.status];
          return (
            <div key={e.id} className="glass-card glass-card-hover p-6 animate-slide-up opacity-0" style={{ animationDelay: `${i * 80 + 200}ms`, animationFillMode: 'forwards' }}>
              {/* Header */}
              <div className="flex items-center justify-between mb-4">
                <div className="flex items-center gap-2">
                  <span className={`status-badge ${sColors.bg} ${sColors.text} ${sColors.border}`}>{e.status.replace('_', ' ')}</span>
                  <span className={`text-xs font-medium px-2 py-0.5 rounded-md ${e.confidence_level === 'HIGH' ? 'text-red-400 bg-red-500/10' : e.confidence_level === 'MEDIUM' ? 'text-amber-400 bg-amber-500/10' : 'text-gray-400 bg-gray-500/10'}`}>{e.confidence_level}</span>
                </div>
                <span className="text-gray-600 text-xs">{timeAgo(e.created_at)}</span>
              </div>

              {/* Match title */}
              <h3 className="text-white font-semibold mb-1">{e.sports_match_title}</h3>
              <p className="text-gray-500 text-sm mb-4">{e.suspect_site}</p>

              {/* Scores */}
              <div className="grid grid-cols-2 gap-4 mb-4">
                <div>
                  <div className="flex items-center justify-between mb-1">
                    <span className="text-gray-500 text-xs">Similarity</span>
                    <span className={`text-sm font-bold ${getScoreColor(e.similarity_score)}`}>{e.similarity_score}%</span>
                  </div>
                  <div className="score-gauge">
                    <div className={`score-gauge-fill ${getScoreBarColor(e.similarity_score)}`} style={{ width: `${e.similarity_score}%` }} />
                  </div>
                </div>
                <div>
                  <div className="flex items-center justify-between mb-1">
                    <span className="text-gray-500 text-xs">Tampering</span>
                    <span className={`text-sm font-bold ${e.tampering_score !== null ? getScoreColor(e.tampering_score) : 'text-gray-600'}`}>
                      {e.tampering_score !== null ? `${e.tampering_score}%` : 'N/A'}
                    </span>
                  </div>
                  <div className="score-gauge">
                    <div className={`score-gauge-fill ${e.tampering_score !== null ? getScoreBarColor(e.tampering_score) : 'bg-gray-700'}`} style={{ width: `${e.tampering_score ?? 0}%` }} />
                  </div>
                </div>
              </div>

              {/* Footer */}
              <div className="flex items-center justify-between pt-3 border-t border-white/[0.06]">
                <span className="text-gray-500 text-xs">Detected: {formatDateTime(e.match_timestamp)}</span>
                <a href={e.source_media_url} target="_blank" rel="noopener noreferrer" className="text-indigo-400 hover:text-indigo-300 text-xs font-medium">View source →</a>
              </div>
            </div>
          );
        })}
      </div>

      {filtered.length === 0 && (
        <div className="glass-card p-12 text-center">
          <p className="text-gray-500">No evidence cases match your filters</p>
        </div>
      )}
    </div>
  );
}

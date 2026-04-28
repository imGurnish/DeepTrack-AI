import { useParams, useNavigate } from 'react-router-dom';
import { mockCandidates, mockEvidence, statusColors, platformColors, formatDateTime } from '../data/mockData';

export default function CandidateDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const candidate = mockCandidates.find((c) => c.id === id);
  const relatedEvidence = mockEvidence.filter((e) => e.candidate_id === id);

  if (!candidate) {
    return (
      <div className="flex flex-col items-center justify-center py-24">
        <p className="text-gray-400 text-lg mb-4">Candidate not found</p>
        <button onClick={() => navigate('/candidates')} className="text-indigo-400 hover:text-indigo-300 text-sm">← Back to Candidates</button>
      </div>
    );
  }

  const sColors = statusColors[candidate.status];
  const pColors = platformColors[candidate.platform];

  return (
    <div className="space-y-6 animate-fade-in">
      {/* Back button */}
      <button onClick={() => navigate('/candidates')} className="flex items-center gap-2 text-gray-400 hover:text-white text-sm transition-colors">
        <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}><path strokeLinecap="round" strokeLinejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" /></svg>
        Back to Candidates
      </button>

      {/* Header */}
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <div className="flex items-center gap-3 mb-2">
            <span className={`status-badge ${pColors.bg} ${pColors.text} ${pColors.border}`}>{candidate.platform}</span>
            <span className={`status-badge ${sColors.bg} ${sColors.text} ${sColors.border}`}><span className={`w-1.5 h-1.5 rounded-full ${sColors.dot}`} />{candidate.status}</span>
          </div>
          <h1 className="text-2xl font-bold text-white mb-1">{candidate.title}</h1>
          <p className="text-gray-500 text-sm">{candidate.account}</p>
        </div>
        <div className="flex gap-2">
          <button className="px-4 py-2 text-sm rounded-xl bg-amber-500/10 text-amber-400 border border-amber-500/20 hover:bg-amber-500/20 transition-colors">Mark Processing</button>
          <button className="px-4 py-2 text-sm rounded-xl bg-red-500/10 text-red-400 border border-red-500/20 hover:bg-red-500/20 transition-colors">Confirm Match</button>
          <button className="px-4 py-2 text-sm rounded-xl bg-gray-500/10 text-gray-400 border border-gray-500/20 hover:bg-gray-500/20 transition-colors">Dismiss</button>
        </div>
      </div>

      {/* Info Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Details */}
        <div className="lg:col-span-2 space-y-6">
          <div className="glass-card p-6">
            <h3 className="text-white font-semibold mb-4">Details</h3>
            <div className="space-y-4">
              <div>
                <p className="text-gray-500 text-xs mb-1">Description</p>
                <p className="text-gray-300 text-sm">{candidate.description}</p>
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <p className="text-gray-500 text-xs mb-1">Source URL</p>
                  <a href={candidate.source_url} target="_blank" rel="noopener noreferrer" className="text-indigo-400 hover:text-indigo-300 text-sm break-all">{candidate.source_url}</a>
                </div>
                <div>
                  <p className="text-gray-500 text-xs mb-1">Media URL</p>
                  <a href={candidate.media_url} target="_blank" rel="noopener noreferrer" className="text-indigo-400 hover:text-indigo-300 text-sm break-all">{candidate.media_url}</a>
                </div>
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <p className="text-gray-500 text-xs mb-1">Crawled At</p>
                  <p className="text-gray-300 text-sm">{formatDateTime(candidate.crawled_at)}</p>
                </div>
                <div>
                  <p className="text-gray-500 text-xs mb-1">Created At</p>
                  <p className="text-gray-300 text-sm">{formatDateTime(candidate.created_at)}</p>
                </div>
              </div>
            </div>
          </div>

          {/* Keywords */}
          <div className="glass-card p-6">
            <h3 className="text-white font-semibold mb-4">Keywords</h3>
            <div className="flex flex-wrap gap-2">
              {candidate.keywords.map((k) => (
                <span key={k} className="px-3 py-1.5 rounded-lg bg-indigo-500/10 text-indigo-300 text-sm border border-indigo-500/20">{k}</span>
              ))}
            </div>
          </div>

          {/* Related Evidence */}
          {relatedEvidence.length > 0 && (
            <div className="glass-card p-6">
              <h3 className="text-white font-semibold mb-4">Related Evidence</h3>
              <div className="space-y-3">
                {relatedEvidence.map((e) => (
                  <div key={e.id} className="p-4 rounded-xl bg-white/[0.02] border border-white/[0.06]">
                    <div className="flex items-center justify-between mb-2">
                      <span className="text-white text-sm font-medium">{e.sports_match_title}</span>
                      <span className={`text-xs font-medium px-2 py-0.5 rounded-md ${e.confidence_level === 'HIGH' ? 'text-red-400 bg-red-500/10' : e.confidence_level === 'MEDIUM' ? 'text-amber-400 bg-amber-500/10' : 'text-gray-400 bg-gray-500/10'}`}>{e.confidence_level}</span>
                    </div>
                    <div className="flex items-center gap-6 text-xs">
                      <span className="text-gray-400">Similarity: <span className="text-indigo-400 font-bold">{e.similarity_score}%</span></span>
                      {e.tampering_score !== null && <span className="text-gray-400">Tampering: <span className="text-amber-400 font-bold">{e.tampering_score}%</span></span>}
                      <span className="text-gray-400">Status: <span className="text-white">{e.status}</span></span>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>

        {/* Sidebar info */}
        <div className="space-y-6">
          <div className="glass-card p-6">
            <h3 className="text-white font-semibold mb-4">Timeline</h3>
            <div className="relative">
              <div className="absolute left-[7px] top-2 bottom-2 w-px bg-white/10" />
              <div className="space-y-6">
                {[
                  { label: 'Discovered by crawler', time: candidate.crawled_at, color: 'bg-blue-400' },
                  { label: 'Ingested into system', time: candidate.created_at, color: 'bg-indigo-400' },
                  ...(candidate.status === 'processing' ? [{ label: 'Processing started', time: candidate.created_at, color: 'bg-amber-400' }] : []),
                  ...(candidate.status === 'matched' ? [{ label: 'Match confirmed', time: candidate.created_at, color: 'bg-red-400' }] : []),
                  ...(candidate.status === 'dismissed' ? [{ label: 'Dismissed by reviewer', time: candidate.created_at, color: 'bg-gray-400' }] : []),
                ].map((event, i) => (
                  <div key={i} className="flex gap-3 items-start">
                    <div className={`w-[15px] h-[15px] rounded-full ${event.color} flex-shrink-0 mt-0.5 ring-4 ring-gray-950`} />
                    <div>
                      <p className="text-white text-sm">{event.label}</p>
                      <p className="text-gray-500 text-xs">{formatDateTime(event.time)}</p>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>

          <div className="glass-card p-6">
            <h3 className="text-white font-semibold mb-4">Candidate ID</h3>
            <p className="text-gray-400 text-sm font-mono bg-white/5 px-3 py-2 rounded-lg break-all">{candidate.id}</p>
          </div>
        </div>
      </div>
    </div>
  );
}

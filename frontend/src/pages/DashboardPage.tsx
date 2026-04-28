import { useNavigate } from 'react-router-dom';
import {
  mockCandidates, mockEvidence, mockSuspectSites,
  dashboardStats, activityData,
  statusColors, platformColors, timeAgo,
} from '../data/mockData';

export default function DashboardPage() {
  const navigate = useNavigate();
  const maxActivity = Math.max(...activityData.map((d) => d.candidates));
  const recentCandidates = mockCandidates.slice(0, 5);
  const recentEvidence = mockEvidence.filter((e) => e.status === 'NEW' || e.status === 'NEEDS_REVIEW').slice(0, 3);
  const platformCounts = {
    google: mockCandidates.filter((c) => c.platform === 'google').length,
    telegram: mockCandidates.filter((c) => c.platform === 'telegram').length,
    instagram: mockCandidates.filter((c) => c.platform === 'instagram').length,
  };

  const kpis = [
    { label: 'Total Candidates', value: dashboardStats.totalCandidates.toLocaleString(), change: `+${dashboardStats.newToday} today`, positive: true, gradient: 'from-blue-500/20 to-indigo-500/20', iconColor: 'text-blue-400',
      icon: <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.8}><path strokeLinecap="round" strokeLinejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 00-3.375-3.375h-1.5A1.125 1.125 0 0113.5 7.125v-1.5a3.375 3.375 0 00-3.375-3.375H8.25m5.231 13.481L15 17.25m-4.5-15H5.625c-.621 0-1.125.504-1.125 1.125v16.5c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 00-9-9zm3.75 11.625a2.625 2.625 0 11-5.25 0 2.625 2.625 0 015.25 0z" /></svg> },
    { label: 'Confirmed Matches', value: dashboardStats.confirmedMatches.toLocaleString(), change: `${dashboardStats.matchRate}% rate`, positive: false, gradient: 'from-red-500/20 to-rose-500/20', iconColor: 'text-red-400',
      icon: <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.8}><path strokeLinecap="round" strokeLinejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126zM12 15.75h.007v.008H12v-.008z" /></svg> },
    { label: 'Active Crawlers', value: '3', change: 'All operational', positive: true, gradient: 'from-emerald-500/20 to-green-500/20', iconColor: 'text-emerald-400',
      icon: <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.8}><path strokeLinecap="round" strokeLinejoin="round" d="M8.288 15.038a5.25 5.25 0 017.424 0M5.106 11.856c3.807-3.808 9.98-3.808 13.788 0M1.924 8.674c5.565-5.565 14.587-5.565 20.152 0M12.53 18.22l-.53.53-.53-.53a.75.75 0 011.06 0z" /></svg> },
    { label: 'Threat Score', value: dashboardStats.threatScore.toString(), change: 'Elevated risk', positive: false, gradient: 'from-amber-500/20 to-orange-500/20', iconColor: 'text-amber-400',
      icon: <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.8}><path strokeLinecap="round" strokeLinejoin="round" d="M3.75 13.5l10.5-11.25L12 10.5h8.25L9.75 21.75 12 13.5H3.75z" /></svg> },
  ];

  return (
    <div className="space-y-8">
      {/* Header */}
      <div className="animate-fade-in">
        <div className="inline-flex items-center gap-2 bg-indigo-500/10 border border-indigo-500/20 rounded-full px-4 py-1.5 mb-3">
          <div className="w-2 h-2 bg-green-400 rounded-full animate-pulse" />
          <span className="text-indigo-300 text-xs font-medium">System Online</span>
        </div>
        <h1 className="text-3xl font-bold text-white mb-1">Dashboard</h1>
        <p className="text-gray-500 text-sm">Real-time overview of content protection activity</p>
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
        {kpis.map((s, i) => (
          <div key={s.label} className="glass-card glass-card-hover p-5 animate-slide-up opacity-0" style={{ animationDelay: `${i * 100}ms`, animationFillMode: 'forwards' }}>
            <div className="flex items-center justify-between mb-4">
              <div className={`w-10 h-10 rounded-xl bg-gradient-to-br ${s.gradient} flex items-center justify-center ${s.iconColor}`}>{s.icon}</div>
              <span className={`text-xs font-medium px-2 py-1 rounded-lg ${s.positive ? 'text-emerald-400 bg-emerald-500/10' : 'text-amber-400 bg-amber-500/10'}`}>{s.change}</span>
            </div>
            <p className="text-gray-500 text-xs mb-1">{s.label}</p>
            <p className="text-white text-2xl font-bold">{s.value}</p>
          </div>
        ))}
      </div>

      {/* Chart + Platform */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2 glass-card p-6 animate-fade-in" style={{ animationDelay: '300ms' }}>
          <div className="flex items-center justify-between mb-6">
            <div>
              <h3 className="text-white font-semibold">Detection Activity</h3>
              <p className="text-gray-500 text-xs mt-0.5">Last 7 days</p>
            </div>
            <div className="flex items-center gap-4 text-xs">
              <span className="flex items-center gap-1.5"><span className="w-2.5 h-2.5 rounded-sm bg-indigo-500" />Candidates</span>
              <span className="flex items-center gap-1.5 text-gray-400"><span className="w-2.5 h-2.5 rounded-sm bg-red-500" />Matches</span>
            </div>
          </div>
          <div className="flex items-end justify-between gap-3 h-[200px]">
            {activityData.map((d, i) => (
              <div key={d.day} className="flex-1 flex flex-col items-center gap-2">
                <div className="flex-1 w-full flex items-end justify-center gap-1">
                  <div className="chart-bar bg-indigo-500/60 hover:bg-indigo-500/90 animate-bar-grow w-[40%]" style={{ height: `${(d.candidates / maxActivity) * 100}%`, animationDelay: `${i * 100}ms` }} />
                  <div className="chart-bar bg-red-500/60 hover:bg-red-500/90 animate-bar-grow w-[40%]" style={{ height: `${(d.matches / maxActivity) * 100}%`, animationDelay: `${i * 100 + 50}ms` }} />
                </div>
                <span className="text-gray-500 text-xs">{d.day}</span>
              </div>
            ))}
          </div>
        </div>

        <div className="glass-card p-6 animate-fade-in" style={{ animationDelay: '400ms' }}>
          <h3 className="text-white font-semibold mb-6">Platform Breakdown</h3>
          <div className="space-y-5">
            {(Object.entries(platformCounts) as [string, number][]).map(([p, count]) => {
              const c = platformColors[p]; const pct = Math.round((count / mockCandidates.length) * 100);
              return (
                <div key={p}>
                  <div className="flex items-center justify-between mb-2">
                    <span className={`status-badge ${c.bg} ${c.text} ${c.border}`}>{p.charAt(0).toUpperCase() + p.slice(1)}</span>
                    <span className="text-gray-400 text-sm font-medium">{count}</span>
                  </div>
                  <div className="score-gauge"><div className={`score-gauge-fill ${p === 'google' ? 'bg-blue-500' : p === 'telegram' ? 'bg-sky-500' : 'bg-pink-500'}`} style={{ width: `${pct}%` }} /></div>
                </div>
              );
            })}
          </div>
          <div className="mt-6 pt-5 border-t border-white/[0.06] space-y-3">
            <div className="flex justify-between"><span className="text-gray-500 text-xs">Avg. Similarity</span><span className="text-white text-sm font-semibold">{dashboardStats.avgSimilarity}%</span></div>
            <div className="flex justify-between"><span className="text-gray-500 text-xs">Processing Queue</span><span className="text-amber-400 text-sm font-semibold">{dashboardStats.processingCount}</span></div>
          </div>
        </div>
      </div>

      {/* Recent + Alerts */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2 glass-card p-6 animate-fade-in" style={{ animationDelay: '500ms' }}>
          <div className="flex items-center justify-between mb-5">
            <h3 className="text-white font-semibold">Recent Candidates</h3>
            <button onClick={() => navigate('/candidates')} className="text-indigo-400 hover:text-indigo-300 text-xs font-medium">View all →</button>
          </div>
          <div className="overflow-x-auto">
            <table className="data-table">
              <thead><tr><th>Title</th><th>Platform</th><th>Status</th><th>Crawled</th></tr></thead>
              <tbody>
                {recentCandidates.map((c) => (
                  <tr key={c.id} className="clickable" onClick={() => navigate(`/candidates/${c.id}`)}>
                    <td><p className="text-white text-sm font-medium truncate max-w-[250px]">{c.title}</p><p className="text-gray-600 text-xs truncate">{c.account}</p></td>
                    <td><span className={`status-badge ${platformColors[c.platform].bg} ${platformColors[c.platform].text} ${platformColors[c.platform].border}`}>{c.platform}</span></td>
                    <td><span className={`status-badge ${statusColors[c.status].bg} ${statusColors[c.status].text} ${statusColors[c.status].border}`}><span className={`w-1.5 h-1.5 rounded-full ${statusColors[c.status].dot}`} />{c.status}</span></td>
                    <td className="text-gray-500 text-xs whitespace-nowrap">{timeAgo(c.crawled_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>

        <div className="glass-card p-6 animate-fade-in" style={{ animationDelay: '600ms' }}>
          <div className="flex items-center justify-between mb-5">
            <h3 className="text-white font-semibold">Pending Alerts</h3>
            <button onClick={() => navigate('/evidence')} className="text-indigo-400 hover:text-indigo-300 text-xs font-medium">View all →</button>
          </div>
          <div className="space-y-3">
            {recentEvidence.map((e) => (
              <div key={e.id} className="p-4 rounded-xl bg-white/[0.02] border border-white/[0.06] hover:bg-white/[0.05] transition-colors cursor-pointer" onClick={() => navigate('/evidence')}>
                <div className="flex items-center justify-between mb-2">
                  <span className={`text-xs font-medium px-2 py-0.5 rounded-md ${e.confidence_level === 'HIGH' ? 'text-red-400 bg-red-500/10' : 'text-amber-400 bg-amber-500/10'}`}>{e.confidence_level}</span>
                  <span className="text-gray-600 text-xs">{timeAgo(e.created_at)}</span>
                </div>
                <p className="text-white text-sm font-medium mb-1">{e.sports_match_title}</p>
                <div className="flex items-center justify-between">
                  <span className="text-gray-500 text-xs">{e.suspect_site}</span>
                  <span className="text-indigo-400 text-sm font-bold">{e.similarity_score}%</span>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Suspect Sites */}
      <div className="glass-card p-6 animate-fade-in" style={{ animationDelay: '700ms' }}>
        <div className="flex items-center justify-between mb-5">
          <h3 className="text-white font-semibold">Top Suspect Sites</h3>
          <span className="text-gray-500 text-xs">By flagginess score</span>
        </div>
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-4">
          {mockSuspectSites.map((site) => (
            <div key={site.id} className="p-4 rounded-xl bg-white/[0.02] border border-white/[0.06] hover:bg-white/[0.05] transition-all hover:-translate-y-0.5">
              <span className={`text-xs px-2 py-0.5 rounded-md ${site.is_blocked ? 'text-red-400 bg-red-500/10' : 'text-gray-400 bg-white/5'}`}>{site.is_blocked ? 'Blocked' : site.site_type.replace('_', ' ')}</span>
              <p className="text-white text-sm font-medium truncate mt-2 mb-1">{site.domain}</p>
              <span className="text-gray-500 text-xs">{site.total_match_count} matches</span>
              <div className="score-gauge mt-2"><div className={`score-gauge-fill ${site.flagginess_score >= 80 ? 'bg-red-500' : site.flagginess_score >= 60 ? 'bg-amber-500' : 'bg-emerald-500'}`} style={{ width: `${site.flagginess_score}%` }} /></div>
              <p className={`text-xs font-semibold mt-1 ${site.flagginess_score >= 80 ? 'text-red-400' : site.flagginess_score >= 60 ? 'text-amber-400' : 'text-emerald-400'}`}>{site.flagginess_score}</p>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

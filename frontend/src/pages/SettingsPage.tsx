import { mockOrganisation, formatDateTime } from '../data/mockData';

export default function SettingsPage() {
  const org = mockOrganisation;

  return (
    <div className="space-y-6">
      <div className="animate-fade-in">
        <h1 className="text-3xl font-bold text-white mb-1">Settings</h1>
        <p className="text-gray-500 text-sm">Organisation profile, crawler configuration, and API settings</p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Organisation Profile */}
        <div className="glass-card p-6 animate-fade-in" style={{ animationDelay: '100ms' }}>
          <h3 className="text-white font-semibold mb-5">Organisation</h3>
          <div className="space-y-4">
            <div>
              <p className="text-gray-500 text-xs mb-1">Name</p>
              <p className="text-white text-sm font-medium">{org.name}</p>
            </div>
            <div>
              <p className="text-gray-500 text-xs mb-1">Contact Email</p>
              <p className="text-indigo-400 text-sm">{org.contact_email}</p>
            </div>
            <div>
              <p className="text-gray-500 text-xs mb-1">Region</p>
              <p className="text-gray-300 text-sm">{org.region}</p>
            </div>
            <div>
              <p className="text-gray-500 text-xs mb-1">Status</p>
              <span className="inline-flex items-center gap-1.5 text-emerald-400 text-sm">
                <span className="w-2 h-2 bg-emerald-400 rounded-full animate-pulse" /> Active
              </span>
            </div>
          </div>
        </div>

        {/* Crawlers */}
        <div className="lg:col-span-2 glass-card p-6 animate-fade-in" style={{ animationDelay: '200ms' }}>
          <h3 className="text-white font-semibold mb-5">Crawler Configuration</h3>
          <div className="space-y-4">
            {org.crawlers.map((crawler) => (
              <div key={crawler.platform} className="p-4 rounded-xl bg-white/[0.02] border border-white/[0.06] flex items-center justify-between">
                <div className="flex items-center gap-4">
                  <div className={`w-10 h-10 rounded-xl flex items-center justify-center ${
                    crawler.platform === 'Google Search' ? 'bg-blue-500/10 text-blue-400' :
                    crawler.platform === 'Telegram' ? 'bg-sky-500/10 text-sky-400' :
                    'bg-pink-500/10 text-pink-400'
                  }`}>
                    {crawler.platform === 'Google Search' ? (
                      <svg className="w-5 h-5" viewBox="0 0 48 48"><path fill="currentColor" d="M24 9.5c3.2 0 5.9 1.1 8.1 2.9l6-6C34.4 3.3 29.5 1 24 1 14.9 1 7.2 6.5 3.9 14.3l7 5.4C12.5 13.6 17.8 9.5 24 9.5z"/></svg>
                    ) : crawler.platform === 'Telegram' ? (
                      <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 24 24"><path d="M11.944 0A12 12 0 0 0 0 12a12 12 0 0 0 12 12 12 12 0 0 0 12-12A12 12 0 0 0 12 0a12 12 0 0 0-.056 0zm4.962 7.224c.1-.002.321.023.465.14a.506.506 0 0 1 .171.325c.016.093.036.306.02.472-.18 1.898-.962 6.502-1.36 8.627-.168.9-.499 1.201-.82 1.23-.696.065-1.225-.46-1.9-.902-1.056-.693-1.653-1.124-2.678-1.8-1.185-.78-.417-1.21.258-1.91.177-.184 3.247-2.977 3.307-3.23.007-.032.014-.15-.056-.212s-.174-.041-.249-.024c-.106.024-1.793 1.14-5.061 3.345-.48.33-.913.49-1.302.48-.428-.008-1.252-.241-1.865-.44-.752-.245-1.349-.374-1.297-.789.027-.216.325-.437.893-.663 3.498-1.524 5.83-2.529 6.998-3.014 3.332-1.386 4.025-1.627 4.476-1.635z"/></svg>
                    ) : (
                      <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 24 24"><path d="M12 2.163c3.204 0 3.584.012 4.85.07 3.252.148 4.771 1.691 4.919 4.919.058 1.265.069 1.645.069 4.849 0 3.205-.012 3.584-.069 4.849-.149 3.225-1.664 4.771-4.919 4.919-1.266.058-1.644.07-4.85.07-3.204 0-3.584-.012-4.849-.07-3.26-.149-4.771-1.699-4.919-4.92-.058-1.265-.07-1.644-.07-4.849 0-3.204.013-3.583.07-4.849.149-3.227 1.664-4.771 4.919-4.919 1.266-.057 1.645-.069 4.849-.069zM12 0C8.741 0 8.333.014 7.053.072 2.695.272.273 2.69.073 7.052.014 8.333 0 8.741 0 12c0 3.259.014 3.668.072 4.948.2 4.358 2.618 6.78 6.98 6.98C8.333 23.986 8.741 24 12 24c3.259 0 3.668-.014 4.948-.072 4.354-.2 6.782-2.618 6.979-6.98.059-1.28.073-1.689.073-4.948 0-3.259-.014-3.667-.072-4.947-.196-4.354-2.617-6.78-6.979-6.98C15.668.014 15.259 0 12 0zm0 5.838a6.162 6.162 0 100 12.324 6.162 6.162 0 000-12.324zM12 16a4 4 0 110-8 4 4 0 010 8zm6.406-11.845a1.44 1.44 0 100 2.881 1.44 1.44 0 000-2.881z"/></svg>
                    )}
                  </div>
                  <div>
                    <p className="text-white text-sm font-medium">{crawler.platform}</p>
                    <p className="text-gray-500 text-xs">{crawler.schedule} • Last run: {formatDateTime(crawler.last_run)}</p>
                  </div>
                </div>
                <div className="flex items-center gap-4">
                  <span className="text-gray-400 text-xs">{crawler.results_last_run} results</span>
                  <div className={`w-10 h-6 rounded-full flex items-center px-0.5 transition-colors ${crawler.enabled ? 'bg-indigo-500' : 'bg-gray-700'}`}>
                    <div className={`w-5 h-5 bg-white rounded-full shadow transition-transform ${crawler.enabled ? 'translate-x-4' : 'translate-x-0'}`} />
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* API Keys + Notifications */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="glass-card p-6 animate-fade-in" style={{ animationDelay: '300ms' }}>
          <h3 className="text-white font-semibold mb-5">API Keys</h3>
          <div className="space-y-4">
            {[
              { name: 'Backend API Key', value: 'dt_live_••••••••••••K7xQ', active: true },
              { name: 'n8n Webhook Secret', value: 'whsec_••••••••••••9mPz', active: true },
              { name: 'Firebase Project ID', value: 'deeptrack-ai-prod', active: true },
            ].map((key) => (
              <div key={key.name} className="flex items-center justify-between p-3 rounded-xl bg-white/[0.02] border border-white/[0.06]">
                <div>
                  <p className="text-white text-sm font-medium">{key.name}</p>
                  <p className="text-gray-500 text-xs font-mono mt-0.5">{key.value}</p>
                </div>
                <span className={`text-xs px-2 py-0.5 rounded-md ${key.active ? 'text-emerald-400 bg-emerald-500/10' : 'text-gray-400 bg-gray-500/10'}`}>
                  {key.active ? 'Active' : 'Inactive'}
                </span>
              </div>
            ))}
          </div>
        </div>

        <div className="glass-card p-6 animate-fade-in" style={{ animationDelay: '400ms' }}>
          <h3 className="text-white font-semibold mb-5">Notifications</h3>
          <div className="space-y-4">
            {[
              { label: 'High-confidence match alerts', description: 'Notify when similarity > 90%', enabled: true },
              { label: 'New suspect site detected', description: 'Notify for new domains', enabled: true },
              { label: 'Crawler failure alerts', description: 'Notify when crawlers fail', enabled: true },
              { label: 'Weekly summary report', description: 'Email digest every Monday', enabled: false },
            ].map((n) => (
              <div key={n.label} className="flex items-center justify-between">
                <div>
                  <p className="text-white text-sm">{n.label}</p>
                  <p className="text-gray-500 text-xs">{n.description}</p>
                </div>
                <div className={`w-10 h-6 rounded-full flex items-center px-0.5 transition-colors cursor-pointer ${n.enabled ? 'bg-indigo-500' : 'bg-gray-700'}`}>
                  <div className={`w-5 h-5 bg-white rounded-full shadow transition-transform ${n.enabled ? 'translate-x-4' : 'translate-x-0'}`} />
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}

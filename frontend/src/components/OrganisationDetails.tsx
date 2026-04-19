import { useOrg } from './OrganisationProtectedRoute';

export default function OrganisationDetails() {
  const { organisation } = useOrg();

  if (!organisation) return null;

  return (
    <div className="bg-white/5 backdrop-blur border border-white/10 rounded-3xl p-8 mb-10">
      <div className="flex items-center gap-4 mb-6">
        <div className="w-14 h-14 bg-indigo-500/10 border border-indigo-500/20 rounded-2xl flex items-center justify-center">
          <svg className="w-7 h-7 text-indigo-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
            <path strokeLinecap="round" strokeLinejoin="round" d="M3.75 21h16.5M4.5 3h15M5.25 3v18m13.5-18v18M9 6.75h1.5m-1.5 3h1.5m-1.5 3h1.5m3-6H15m-1.5 3H15m-1.5 3H15M9 21v-3.375c0-.621.504-1.125 1.125-1.125h3.75c.621 0 1.125.504 1.125 1.125V21" />
          </svg>
        </div>
        <div>
          <h2 className="text-2xl font-bold text-white">{organisation.name}</h2>
          <div className="flex items-center gap-2 mt-1">
            <div className={`w-2 h-2 rounded-full ${organisation.isActive ? 'bg-green-400' : 'bg-red-400'}`} />
            <span className="text-sm text-gray-400">
              {organisation.isActive ? 'Active Workspace' : 'Inactive Workspace'}
            </span>
          </div>
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div className="bg-white/[0.03] rounded-2xl p-5 border border-white/5">
          <p className="text-gray-500 text-xs mb-1">Contact Email</p>
          <p className="text-white text-sm font-medium">{organisation.contactEmail}</p>
        </div>
        
        <div className="bg-white/[0.03] rounded-2xl p-5 border border-white/5">
          <p className="text-gray-500 text-xs mb-1">Billing Address</p>
          <p className="text-white text-sm font-medium">
            {organisation.billingAddress || <span className="text-gray-600 italic">Not provided</span>}
          </p>
        </div>

        <div className="bg-white/[0.03] rounded-2xl p-5 border border-white/5">
          <p className="text-gray-500 text-xs mb-1">Region</p>
          <p className="text-white text-sm font-medium items-center flex gap-1.5">
            {organisation.region ? (
              <>{organisation.region}</>
            ) : (
              <span className="text-gray-600 italic">Global</span>
            )}
          </p>
        </div>
      </div>
    </div>
  );
}

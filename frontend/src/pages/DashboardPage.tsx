import { useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import OrganisationDetails from '../components/OrganisationDetails';

export default function DashboardPage() {
  const { user, signOut } = useAuth();
  const navigate = useNavigate();

  const handleSignOut = async () => {
    await signOut();
    navigate('/login', { replace: true });
  };

  return (
    <div className="min-h-screen bg-gray-950 relative overflow-hidden">
      {/* Ambient glow */}
      <div className="absolute top-[-5%] right-[-5%] w-[400px] h-[400px] bg-indigo-600/15 rounded-full blur-[100px] pointer-events-none" />
      <div className="absolute bottom-[-5%] left-[-5%] w-[400px] h-[400px] bg-violet-600/15 rounded-full blur-[100px] pointer-events-none" />

      {/* Navbar */}
      <nav className="relative z-10 border-b border-white/5 bg-white/[0.02] backdrop-blur-sm">
        <div className="max-w-7xl mx-auto px-6 py-4 flex items-center justify-between">
          {/* Brand */}
          <div className="flex items-center gap-3">
            <div className="w-9 h-9 bg-gradient-to-br from-indigo-500 to-violet-600 rounded-xl flex items-center justify-center shadow-md shadow-indigo-500/30">
              <svg className="w-5 h-5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.8}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M2.036 12.322a1.012 1.012 0 010-.639C3.423 7.51 7.36 4.5 12 4.5c4.638 0 8.573 3.007 9.963 7.178.07.207.07.431 0 .639C20.577 16.49 16.64 19.5 12 19.5c-4.638 0-8.573-3.007-9.963-7.178z" />
                <path strokeLinecap="round" strokeLinejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
              </svg>
            </div>
            <span className="text-white font-bold text-lg tracking-tight">
              DeepTrack<span className="text-indigo-400"> AI</span>
            </span>
          </div>

          {/* User info + sign out */}
          <div className="flex items-center gap-4">
            <div className="hidden sm:flex items-center gap-3 bg-white/5 border border-white/10 rounded-2xl px-4 py-2">
              {user?.photoURL && (
                <img
                  src={user.photoURL}
                  alt={user.displayName || 'User'}
                  className="w-8 h-8 rounded-full ring-2 ring-indigo-500/40"
                />
              )}
              <div className="text-left">
                <p className="text-white text-sm font-medium leading-none">{user?.displayName}</p>
                <p className="text-gray-500 text-xs mt-0.5">{user?.email}</p>
              </div>
            </div>
            <button
              id="sign-out-btn"
              onClick={handleSignOut}
              className="
                flex items-center gap-2 text-sm
                bg-red-500/10 hover:bg-red-500/20
                text-red-400 hover:text-red-300
                border border-red-500/20 hover:border-red-500/40
                px-4 py-2 rounded-xl
                transition-all duration-200
                hover:scale-[1.02] active:scale-[0.98]
              "
            >
              <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M15.75 9V5.25A2.25 2.25 0 0013.5 3h-6a2.25 2.25 0 00-2.25 2.25v13.5A2.25 2.25 0 007.5 21h6a2.25 2.25 0 002.25-2.25V15M12 9l-3 3m0 0l3 3m-3-3h12.75" />
              </svg>
              Sign out
            </button>
          </div>
        </div>
      </nav>

      {/* Main content */}
      <main className="relative z-10 max-w-7xl mx-auto px-6 py-12">
        {/* Welcome header */}
        <div className="mb-10">
          <div className="inline-flex items-center gap-2 bg-indigo-500/10 border border-indigo-500/20 rounded-full px-4 py-1.5 mb-4">
            <div className="w-2 h-2 bg-green-400 rounded-full animate-pulse" />
            <span className="text-indigo-300 text-xs font-medium">Authenticated</span>
          </div>
          <h1 className="text-4xl font-bold text-white mb-2">
            Welcome, {user?.displayName?.split(' ')[0]} 👋
          </h1>
          <p className="text-gray-400">You're signed in successfully via Google OAuth.</p>
        </div>

        <OrganisationDetails />

        {/* Profile card */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-10">
          <div className="md:col-span-1 bg-white/5 backdrop-blur border border-white/10 rounded-3xl p-6 flex flex-col items-center gap-4">
            {user?.photoURL ? (
              <img
                src={user.photoURL}
                alt={user.displayName || 'User'}
                className="w-24 h-24 rounded-full ring-4 ring-indigo-500/30 shadow-xl shadow-indigo-500/20"
              />
            ) : (
              <div className="w-24 h-24 rounded-full bg-indigo-600 flex items-center justify-center text-3xl font-bold text-white">
                {user?.displayName?.[0] ?? '?'}
              </div>
            )}
            <div className="text-center">
              <h2 className="text-white font-semibold text-lg">{user?.displayName}</h2>
              <p className="text-gray-400 text-sm">{user?.email}</p>
            </div>
            <div className="w-full h-px bg-white/10" />
            <div className="flex items-center gap-2 text-xs">
              {user?.emailVerified ? (
                <>
                  <span className="text-green-400 text-base">✓</span>
                  <span className="text-gray-400">Email verified</span>
                </>
              ) : (
                <>
                  <span className="text-yellow-400 text-base">!</span>
                  <span className="text-gray-400">Email not verified</span>
                </>
              )}
            </div>
          </div>

          {/* Stats cards */}
          <div className="md:col-span-2 grid grid-cols-1 sm:grid-cols-2 gap-6">
            {[
              {
                label: 'Auth Provider',
                value: 'Google OAuth 2.0',
                icon: (
                  <svg className="w-5 h-5" viewBox="0 0 48 48">
                    <path fill="#EA4335" d="M24 9.5c3.2 0 5.9 1.1 8.1 2.9l6-6C34.4 3.3 29.5 1 24 1 14.9 1 7.2 6.5 3.9 14.3l7 5.4C12.5 13.6 17.8 9.5 24 9.5z"/>
                    <path fill="#4285F4" d="M46.5 24.5c0-1.6-.1-3.1-.4-4.5H24v8.5h12.7c-.6 3-2.3 5.5-4.8 7.2l7.4 5.7C43.5 37.4 46.5 31.4 46.5 24.5z"/>
                    <path fill="#FBBC05" d="M10.9 28.3A14.7 14.7 0 0 1 9.5 24c0-1.5.3-2.9.7-4.3l-7-5.4A23.9 23.9 0 0 0 1 24c0 3.9.9 7.5 2.9 10.7l7-5.4z"/>
                    <path fill="#34A853" d="M24 47c5.5 0 10.1-1.8 13.5-4.9l-7.4-5.7c-1.8 1.2-4.1 2-6.1 2-6.2 0-11.5-4.1-13.1-9.8l-7 5.4C7.2 41.5 14.9 47 24 47z"/>
                  </svg>
                ),
                color: 'blue',
              },
              {
                label: 'Session Status',
                value: 'Active',
                icon: (
                  <svg className="w-5 h-5 text-green-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                    <path strokeLinecap="round" strokeLinejoin="round" d="M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z" />
                  </svg>
                ),
                color: 'green',
              },
              {
                label: 'Firebase UID',
                value: user?.uid ? `${user.uid.slice(0, 16)}…` : '—',
                icon: (
                  <svg className="w-5 h-5 text-indigo-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                    <path strokeLinecap="round" strokeLinejoin="round" d="M7.864 4.243A7.5 7.5 0 0119.5 10.5c0 2.92-.556 5.709-1.568 8.268M5.742 6.364A7.465 7.465 0 004.5 10.5a7.464 7.464 0 01-1.15 3.993m1.989 3.559A11.209 11.209 0 008.25 10.5a3.75 3.75 0 117.5 0c0 .527-.021 1.049-.064 1.565M12 10.5a14.94 14.94 0 01-3.6 9.75m6.633-4.596a18.666 18.666 0 01-2.485 5.33" />
                  </svg>
                ),
                color: 'indigo',
              },
              {
                label: 'Backend Token',
                value: 'Verified ✓',
                icon: (
                  <svg className="w-5 h-5 text-violet-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                    <path strokeLinecap="round" strokeLinejoin="round" d="M15.75 5.25a3 3 0 013 3m3 0a6 6 0 01-7.029 5.912c-.563-.097-1.159.026-1.563.43L10.5 17.25H8.25v2.25H6v2.25H2.25v-2.818c0-.597.237-1.17.659-1.591l6.499-6.499c.404-.404.527-1 .43-1.563A6 6 0 1121.75 8.25z" />
                  </svg>
                ),
                color: 'violet',
              },
            ].map((stat) => (
              <div
                key={stat.label}
                className="bg-white/5 backdrop-blur border border-white/10 rounded-2xl p-5 hover:bg-white/[0.08] transition-colors duration-200"
              >
                <div className="flex items-center gap-3 mb-3">
                  <div className="w-9 h-9 rounded-xl bg-white/5 flex items-center justify-center">
                    {stat.icon}
                  </div>
                </div>
                <p className="text-gray-500 text-xs mb-1">{stat.label}</p>
                <p className="text-white font-semibold text-sm">{stat.value}</p>
              </div>
            ))}
          </div>
        </div>

        {/* Next steps placeholder */}
        <div className="bg-gradient-to-br from-indigo-500/10 to-violet-500/10 border border-indigo-500/20 rounded-3xl p-8 text-center">
          <div className="w-12 h-12 bg-indigo-500/20 rounded-2xl flex items-center justify-center mx-auto mb-4">
            <svg className="w-6 h-6 text-indigo-400" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M3.75 13.5l10.5-11.25L12 10.5h8.25L9.75 21.75 12 13.5H3.75z" />
            </svg>
          </div>
          <h3 className="text-white font-semibold text-lg mb-2">Dashboard Coming Soon</h3>
          <p className="text-gray-400 text-sm max-w-md mx-auto mb-6">
            Your infringement detection dashboard is being built.
          </p>
        </div>
      </main>
    </div>
  );
}

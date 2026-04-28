import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

export default function LoginPage() {
  const { signInWithGoogle, signInWithEmail, signUpWithEmail, user } = useAuth();
  const navigate = useNavigate();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Email/password form state
  const [isSignUp, setIsSignUp] = useState(false);
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [displayName, setDisplayName] = useState('');

  // If already signed in, redirect immediately
  if (user) {
    navigate('/dashboard', { replace: true });
    return null;
  }

  const handleGoogleSignIn = async () => {
    setLoading(true);
    setError('');
    try {
      await signInWithGoogle();
      navigate('/dashboard', { replace: true });
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : 'Sign-in failed. Please try again.';
      if (!message.includes('popup-closed-by-user')) {
        setError(message);
      }
    } finally {
      setLoading(false);
    }
  };

  const handleEmailSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError('');

    // Basic validation
    if (!email || !password) {
      setError('Please enter both email and password.');
      setLoading(false);
      return;
    }
    if (isSignUp && !displayName.trim()) {
      setError('Please enter your full name.');
      setLoading(false);
      return;
    }
    if (password.length < 6) {
      setError('Password must be at least 6 characters.');
      setLoading(false);
      return;
    }

    try {
      if (isSignUp) {
        await signUpWithEmail(email, password, displayName.trim());
      } else {
        await signInWithEmail(email, password);
      }
      navigate('/dashboard', { replace: true });
    } catch (err: unknown) {
      const message = err instanceof Error ? err.message : 'Authentication failed.';
      // Friendly error messages
      if (message.includes('user-not-found') || message.includes('invalid-credential')) {
        setError('No account found with this email. Try signing up instead.');
      } else if (message.includes('wrong-password')) {
        setError('Incorrect password. Please try again.');
      } else if (message.includes('email-already-in-use')) {
        setError('An account with this email already exists. Try signing in.');
      } else if (message.includes('invalid-email')) {
        setError('Please enter a valid email address.');
      } else if (message.includes('weak-password')) {
        setError('Password is too weak. Use at least 6 characters.');
      } else {
        setError(message);
      }
    } finally {
      setLoading(false);
    }
  };

  const inputClass = `
    w-full bg-white/5 border border-white/10 text-white text-sm
    rounded-xl px-4 py-3.5
    placeholder-gray-500
    focus:outline-none focus:border-indigo-500/50 focus:ring-1 focus:ring-indigo-500/30
    transition-all duration-200
  `;

  return (
    <div className="min-h-screen bg-gray-950 flex items-center justify-center relative overflow-hidden">
      {/* Ambient glow orbs */}
      <div className="absolute top-[-10%] left-[-10%] w-[500px] h-[500px] bg-indigo-600/20 rounded-full blur-[120px] pointer-events-none" />
      <div className="absolute bottom-[-10%] right-[-10%] w-[500px] h-[500px] bg-violet-600/20 rounded-full blur-[120px] pointer-events-none" />

      {/* Card */}
      <div className="relative z-10 w-full max-w-md mx-4">
        {/* Glass card */}
        <div className="bg-white/5 backdrop-blur-xl border border-white/10 rounded-3xl p-10 shadow-2xl shadow-black/60">

          {/* Logo / Brand */}
          <div className="flex flex-col items-center mb-8">
            <div className="w-16 h-16 bg-gradient-to-br from-indigo-500 to-violet-600 rounded-2xl flex items-center justify-center mb-4 shadow-lg shadow-indigo-500/30">
              <svg className="w-8 h-8 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.8}>
                <path strokeLinecap="round" strokeLinejoin="round" d="M2.036 12.322a1.012 1.012 0 010-.639C3.423 7.51 7.36 4.5 12 4.5c4.638 0 8.573 3.007 9.963 7.178.07.207.07.431 0 .639C20.577 16.49 16.64 19.5 12 19.5c-4.638 0-8.573-3.007-9.963-7.178z" />
                <path strokeLinecap="round" strokeLinejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
              </svg>
            </div>
            <h1 className="text-3xl font-bold text-white tracking-tight">DeepTrack<span className="text-indigo-400"> AI</span></h1>
            <p className="text-gray-400 text-sm mt-1 text-center">
              Intelligent sports rights infringement detection
            </p>
          </div>

          {/* Title */}
          <div className="mb-6 text-center">
            <h2 className="text-xl font-semibold text-white">{isSignUp ? 'Create an account' : 'Welcome back'}</h2>
            <p className="text-gray-500 text-sm mt-1">
              {isSignUp ? 'Sign up to get started' : 'Sign in to access your dashboard'}
            </p>
          </div>

          {/* Error */}
          {error && (
            <div className="mb-5 px-4 py-3 bg-red-500/10 border border-red-500/20 rounded-xl text-red-400 text-sm text-center">
              {error}
            </div>
          )}

          {/* Email/Password Form */}
          <form onSubmit={handleEmailSubmit} className="space-y-3 mb-5">
            {isSignUp && (
              <input
                id="display-name-input"
                type="text"
                placeholder="Full name"
                value={displayName}
                onChange={(e) => setDisplayName(e.target.value)}
                className={inputClass}
                autoComplete="name"
              />
            )}
            <input
              id="email-input"
              type="email"
              placeholder="Email address"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className={inputClass}
              autoComplete="email"
            />
            <input
              id="password-input"
              type="password"
              placeholder="Password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className={inputClass}
              autoComplete={isSignUp ? 'new-password' : 'current-password'}
            />
            <button
              id="email-submit-btn"
              type="submit"
              disabled={loading}
              className="
                w-full flex items-center justify-center gap-2
                bg-gradient-to-r from-indigo-600 to-violet-600
                hover:from-indigo-500 hover:to-violet-500
                text-white font-semibold text-sm
                px-6 py-3.5 rounded-xl
                shadow-lg shadow-indigo-500/25
                transition-all duration-200
                hover:shadow-xl hover:shadow-indigo-500/30 hover:scale-[1.02]
                active:scale-[0.99]
                disabled:opacity-60 disabled:cursor-not-allowed disabled:scale-100
              "
            >
              {loading ? (
                <div className="w-5 h-5 border-2 border-white/30 border-t-white rounded-full animate-spin" />
              ) : (
                <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                  <path strokeLinecap="round" strokeLinejoin="round" d="M21.75 6.75v10.5a2.25 2.25 0 01-2.25 2.25h-15a2.25 2.25 0 01-2.25-2.25V6.75m19.5 0A2.25 2.25 0 0019.5 4.5h-15a2.25 2.25 0 00-2.25 2.25m19.5 0v.243a2.25 2.25 0 01-1.07 1.916l-7.5 4.615a2.25 2.25 0 01-2.36 0L3.32 8.91a2.25 2.25 0 01-1.07-1.916V6.75" />
                </svg>
              )}
              {loading ? 'Please wait…' : isSignUp ? 'Create Account' : 'Sign In'}
            </button>
          </form>

          {/* Toggle sign-in / sign-up */}
          <p className="text-center text-gray-500 text-sm mb-5">
            {isSignUp ? 'Already have an account?' : "Don't have an account?"}{' '}
            <button
              type="button"
              onClick={() => { setIsSignUp(!isSignUp); setError(''); }}
              className="text-indigo-400 hover:text-indigo-300 font-medium transition-colors"
            >
              {isSignUp ? 'Sign in' : 'Sign up'}
            </button>
          </p>

          {/* Divider */}
          <div className="flex items-center gap-3 mb-5">
            <div className="flex-1 h-px bg-white/10" />
            <span className="text-gray-600 text-xs">or continue with</span>
            <div className="flex-1 h-px bg-white/10" />
          </div>

          {/* Google Sign-in Button */}
          <button
            id="google-signin-btn"
            onClick={handleGoogleSignIn}
            disabled={loading}
            className="
              group w-full flex items-center justify-center gap-3
              bg-white hover:bg-gray-50 active:bg-gray-100
              text-gray-800 font-semibold text-sm
              px-6 py-3.5 rounded-xl
              border border-white/20
              shadow-lg shadow-black/20
              transition-all duration-200
              hover:shadow-xl hover:shadow-indigo-500/10 hover:scale-[1.02]
              active:scale-[0.99]
              disabled:opacity-60 disabled:cursor-not-allowed disabled:scale-100
            "
          >
            {loading ? (
              <div className="w-5 h-5 border-2 border-gray-400 border-t-indigo-600 rounded-full animate-spin" />
            ) : (
              <svg className="w-5 h-5 flex-shrink-0" viewBox="0 0 48 48">
                <path fill="#EA4335" d="M24 9.5c3.2 0 5.9 1.1 8.1 2.9l6-6C34.4 3.3 29.5 1 24 1 14.9 1 7.2 6.5 3.9 14.3l7 5.4C12.5 13.6 17.8 9.5 24 9.5z"/>
                <path fill="#4285F4" d="M46.5 24.5c0-1.6-.1-3.1-.4-4.5H24v8.5h12.7c-.6 3-2.3 5.5-4.8 7.2l7.4 5.7C43.5 37.4 46.5 31.4 46.5 24.5z"/>
                <path fill="#FBBC05" d="M10.9 28.3A14.7 14.7 0 0 1 9.5 24c0-1.5.3-2.9.7-4.3l-7-5.4A23.9 23.9 0 0 0 1 24c0 3.9.9 7.5 2.9 10.7l7-5.4z"/>
                <path fill="#34A853" d="M24 47c5.5 0 10.1-1.8 13.5-4.9l-7.4-5.7c-1.8 1.2-4.1 2-6.1 2-6.2 0-11.5-4.1-13.1-9.8l-7 5.4C7.2 41.5 14.9 47 24 47z"/>
              </svg>
            )}
            {loading ? 'Signing in…' : 'Google'}
          </button>

          {/* Secured by */}
          <div className="flex items-center justify-center gap-2 mt-5">
            <svg className="w-3.5 h-3.5 text-gray-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M16.5 10.5V6.75a4.5 4.5 0 10-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z" />
            </svg>
            <span className="text-gray-600 text-xs">Secured by Firebase Auth</span>
          </div>

          {/* Footer note */}
          <p className="text-center text-gray-600 text-xs leading-relaxed mt-4">
            By signing in, you agree to our{' '}
            <span className="text-indigo-400 cursor-pointer hover:underline">Terms of Service</span>{' '}
            and{' '}
            <span className="text-indigo-400 cursor-pointer hover:underline">Privacy Policy</span>.
          </p>
        </div>

        {/* Bottom tag */}
        <p className="text-center text-gray-700 text-xs mt-6">
          DeepTrack AI © {new Date().getFullYear()} · All rights reserved
        </p>
      </div>
    </div>
  );
}

import { useState, useEffect, createContext, useContext } from 'react';
import type { ReactNode } from 'react';
import { Navigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

export interface Organisation {
  id: string;
  name: string;
  contactEmail: string;
  billingAddress?: string;
  region?: string;
  isActive: boolean;
}

interface OrgContextType {
  organisation: Organisation | null;
  loading: boolean;
  refreshOrg: () => Promise<void>;
}

const OrgContext = createContext<OrgContextType>({
  organisation: null,
  loading: true,
  refreshOrg: async () => {},
});

export const useOrg = () => useContext(OrgContext);

interface Props {
  children: ReactNode;
}

export default function OrganisationProtectedRoute({ children }: Props) {
  const { user, loading: authLoading } = useAuth();
  const [organisation, setOrganisation] = useState<Organisation | null>(null);
  const [loading, setLoading] = useState(true);

  const fetchOrg = async () => {
    if (!user) return;
    try {
      const token = await user.getIdToken();
      const res = await fetch('http://localhost:3001/auth/org', {
        headers: {
          'Authorization': `Bearer ${token}`
        }
      });
      if (res.status === 404) {
        setOrganisation(null);
      } else if (res.ok) {
        const data = await res.json();
        setOrganisation(data);
      }
    } catch (err) {
      console.error("Failed to fetch org", err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (!authLoading && user) {
      fetchOrg();
    } else if (!authLoading && !user) {
      setLoading(false);
    }
  }, [user, authLoading]);

  // Combined Loading state
  if (authLoading || loading) {
    return (
      <div className="min-h-screen bg-gray-950 flex items-center justify-center">
        <div className="flex flex-col items-center gap-4">
          <div className="w-12 h-12 border-4 border-indigo-500 border-t-transparent rounded-full animate-spin" />
          <span className="text-gray-400 text-sm">Loading organisation layer…</span>
        </div>
      </div>
    );
  }

  // If no user, defer to the outer ProtectedRoute 
  if (!user) {
    return <Navigate to="/login" replace />;
  }

  // Force onboarding if org is missing and we aren't already there
  if (!organisation && window.location.pathname !== '/onboarding') {
    return <Navigate to="/onboarding" replace />;
  }

  // Prevent accessing onboarding if org exists
  if (organisation && window.location.pathname === '/onboarding') {
    return <Navigate to="/dashboard" replace />;
  }

  return (
    <OrgContext.Provider value={{ organisation, loading, refreshOrg: fetchOrg }}>
      {children}
    </OrgContext.Provider>
  );
}

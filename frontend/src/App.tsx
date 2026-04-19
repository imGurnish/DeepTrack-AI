import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { AuthProvider } from './context/AuthContext';
import OrganisationProtectedRoute from './components/OrganisationProtectedRoute';
import LoginPage from './pages/LoginPage';
import DashboardPage from './pages/DashboardPage';
import OrganisationOnboardingPage from './pages/OrganisationOnboardingPage';
import './App.css';

function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <Routes>
          {/* Public */}
          <Route path="/login" element={<LoginPage />} />

          {/* Protected & Org Enforced Routes */}
          <Route
            path="/dashboard"
            element={
              <OrganisationProtectedRoute>
                <DashboardPage />
              </OrganisationProtectedRoute>
            }
          />

          <Route
            path="/onboarding"
            element={
              <OrganisationProtectedRoute>
                <OrganisationOnboardingPage />
              </OrganisationProtectedRoute>
            }
          />

          {/* Default redirect */}
          <Route path="*" element={<Navigate to="/dashboard" replace />} />
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  );
}

export default App;

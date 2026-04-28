import { useState } from 'react';
import Sidebar from './Sidebar';

interface Props {
  children: React.ReactNode;
}

export default function DashboardLayout({ children }: Props) {
  // Track collapsed state to adjust margin — sidebar handles its own collapsed state.
  // We use a simpler approach: always leave room for the sidebar with ml.
  const [sidebarExpanded] = useState(true);

  return (
    <div className="min-h-screen bg-gray-950 relative overflow-hidden">
      {/* Ambient glow orbs */}
      <div className="fixed top-[-8%] right-[-5%] w-[500px] h-[500px] bg-indigo-600/10 rounded-full blur-[140px] pointer-events-none" />
      <div className="fixed bottom-[-8%] left-[20%] w-[400px] h-[400px] bg-violet-600/10 rounded-full blur-[120px] pointer-events-none" />
      <div className="fixed top-[40%] left-[-5%] w-[300px] h-[300px] bg-blue-600/8 rounded-full blur-[100px] pointer-events-none" />

      {/* Sidebar */}
      <Sidebar />

      {/* Main content — offset to clear the sidebar */}
      <main
        className={`
          transition-all duration-300 ease-in-out
          ${sidebarExpanded ? 'ml-[260px]' : 'ml-[72px]'}
          min-h-screen
        `}
      >
        <div className="max-w-[1400px] mx-auto px-6 lg:px-8 py-8">
          {children}
        </div>
      </main>
    </div>
  );
}

import { Loader2, Sparkles } from 'lucide-react';
import Sidebar from './components/Sidebar.jsx';
import Toast from './components/Toast.jsx';
import Topbar from './components/Topbar.jsx';
import { useApp } from './context/AppContext.jsx';
import { useAuth } from './context/AuthContext.jsx';
import AuthPage from './pages/AuthPage.jsx';
import ChatPage from './pages/ChatPage.jsx';
import DocumentsPage from './pages/DocumentsPage.jsx';
import GoalsPage from './pages/GoalsPage.jsx';
import LeaderboardPage from './pages/LeaderboardPage.jsx';
import NotesPage from './pages/NotesPage.jsx';
import ProfilePage from './pages/ProfilePage.jsx';
import QuizzesPage from './pages/QuizzesPage.jsx';
import StatsPage from './pages/StatsPage.jsx';

const pages = {
  chat: ChatPage,
  goals: GoalsPage,
  notes: NotesPage,
  documents: DocumentsPage,
  quizzes: QuizzesPage,
  stats: StatsPage,
  leaderboard: LeaderboardPage,
  profile: ProfilePage,
};

export default function App() {
  const { tab } = useApp();
  const { profile, booting } = useAuth();

  if (booting) {
    return (
      <div className="auth-loading-screen">
        <div className="brand-mark">
          <Sparkles size={24} />
        </div>
        <div>
          <strong>Записки</strong>
          <span>Восстанавливаем сессию…</span>
        </div>
        <Loader2 size={20} className="spin" />
      </div>
    );
  }

  if (!profile) {
    return <AuthPage />;
  }

  const Page = pages[tab] ?? ChatPage;

  return (
    <div className="app-shell">
      <Sidebar />
      <div className="app-main">
        <Topbar />
        <main className="page-content">
          <div className="page-transition" key={tab}>
            <Page />
          </div>
        </main>
      </div>
      <Toast />
    </div>
  );
}

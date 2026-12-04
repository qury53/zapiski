import Sidebar from './components/Sidebar.jsx';
import Toast from './components/Toast.jsx';
import Topbar from './components/Topbar.jsx';
import { useApp } from './context/AppContext.jsx';
import ChatPage from './pages/ChatPage.jsx';
import LeaderboardPage from './pages/LeaderboardPage.jsx';
import NotesPage from './pages/NotesPage.jsx';
import QuizzesPage from './pages/QuizzesPage.jsx';
import StatsPage from './pages/StatsPage.jsx';

const pages = {
  chat: ChatPage,
  notes: NotesPage,
  quizzes: QuizzesPage,
  stats: StatsPage,
  leaderboard: LeaderboardPage,
};

export default function App() {
  const { tab } = useApp();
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

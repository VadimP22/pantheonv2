import { Route, Routes } from 'react-router-dom'
import AppLayout from './shared/AppLayout/ui/AppLayout.tsx'
import Sidebar from './widgets/Sidebar/ui/Sidebar.tsx'
import AppHeader from './widgets/AppHeader/ui/AppHeader.tsx'
import OverviewPage from './pages/Overview/ui/OverviewPage.tsx'
import ProjectsPage from './pages/ProjectsPage/ui/ProjectsPage.tsx'
import CreateProjectPage from './pages/CreateProjectPage/ui/CreateProjectPage.tsx'
import ProjectOverviewPage from './pages/ProjectOverviewPage/ui/ProjectOverviewPage.tsx'
import EditProjectPage from './pages/EditProjectPage/ui/EditProjectPage.tsx'
import StockpilesPage from './pages/StockpilesPage/ui/StockpilesPage.tsx'
import TasksPage from './pages/TasksPage/ui/TasksPage.tsx'
import CreateStockpilePage from './pages/CreateStockpilePage/ui/CreateStockpilePage.tsx'
import StockpileOverviewPage from './pages/StockpileOverviewPage/ui/StockpileOverviewPage.tsx'
import DepositResourcePage from './pages/DepositResourcePage/ui/DepositResourcePage.tsx'
import DepositSpecifiedResourcePage from './pages/DepositSpecifiedResourcePage/ui/DepositSpecifiedResourcePage.tsx'
import CreateTaskPage from './pages/CreateTaskPage/ui/CreateTaskPage.tsx'
import AnnouncementsPage from './pages/AnnouncementsPage/ui/AnnouncementsPage.tsx'
import CreateAnnouncementPage from './pages/CreateAnnouncementPage/ui/CreateAnnouncementPage.tsx'
import TaskDepositPage from './pages/TaskDepositPage/ui/TaskDepositPage.tsx'
import TaskOverviewPage from './pages/TaskOverviewPage/ui/TaskOverviewPage.tsx'
import LoginPage from './pages/LoginPage/ui/LoginPage.tsx'
import NotFoundPage from './pages/NotFoundPage/ui/NotFoundPage.tsx'
import AuthGate from './features/Auth/ui/AuthGate.tsx'

function App() {
  return (
    <Routes>
      <Route path="login" element={<LoginPage />} />
      <Route element={<AuthGate />}>
        <Route element={<AppLayout sidebar={<Sidebar />} header={<AppHeader />} />}>
          <Route index element={<OverviewPage />} />
          <Route path="projects" element={<ProjectsPage />} />
          <Route path="projects/create" element={<CreateProjectPage />} />
          <Route path="projects/:id" element={<ProjectOverviewPage />} />
          <Route path="projects/:id/edit" element={<EditProjectPage />} />
          <Route path="stockpiles" element={<StockpilesPage />} />
          <Route path="tasks" element={<TasksPage />} />
          <Route path="tasks/create" element={<CreateTaskPage />} />
          <Route path="tasks/:id" element={<TaskOverviewPage />} />
          <Route path="tasks/:id/deposit" element={<TaskDepositPage />} />
          <Route path="announcements" element={<AnnouncementsPage />} />
          <Route path="announcements/create" element={<CreateAnnouncementPage />} />
          <Route path="stockpiles/create" element={<CreateStockpilePage />} />
          <Route path="stockpiles/:id" element={<StockpileOverviewPage />} />
          <Route path="stockpiles/:id/deposit" element={<DepositResourcePage />} />
          <Route
            path="stockpiles/:id/deposit/:item_id"
            element={<DepositSpecifiedResourcePage />}
          />
          <Route path="*" element={<NotFoundPage />} />
        </Route>
      </Route>
    </Routes>
  )
}

export default App

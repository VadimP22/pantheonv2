import { lazy, Suspense } from 'react'
import type { ReactNode } from 'react'
import { Route, Routes } from 'react-router-dom'
import AppLayout from './shared/AppLayout/ui/AppLayout.tsx'
import Sidebar from './widgets/Sidebar/ui/Sidebar.tsx'
import AppHeader from './widgets/AppHeader/ui/AppHeader.tsx'
import NotFoundPage from './pages/NotFoundPage/ui/NotFoundPage.tsx'
import AuthGate from './features/Auth/ui/AuthGate.tsx'

const LoginPage = lazy(() => import('./pages/LoginPage/ui/LoginPage.tsx'))
const OverviewPage = lazy(() => import('./pages/Overview/ui/OverviewPage.tsx'))
const ProjectsPage = lazy(() => import('./pages/ProjectsPage/ui/ProjectsPage.tsx'))
const CreateProjectPage = lazy(() => import('./pages/CreateProjectPage/ui/CreateProjectPage.tsx'))
const ProjectOverviewPage = lazy(() => import('./pages/ProjectOverviewPage/ui/ProjectOverviewPage.tsx'))
const EditProjectPage = lazy(() => import('./pages/EditProjectPage/ui/EditProjectPage.tsx'))
const StockpilesPage = lazy(() => import('./pages/StockpilesPage/ui/StockpilesPage.tsx'))
const TasksPage = lazy(() => import('./pages/TasksPage/ui/TasksPage.tsx'))
const CreateStockpilePage = lazy(() => import('./pages/CreateStockpilePage/ui/CreateStockpilePage.tsx'))
const StockpileOverviewPage = lazy(() => import('./pages/StockpileOverviewPage/ui/StockpileOverviewPage.tsx'))
const DepositResourcePage = lazy(() => import('./pages/DepositResourcePage/ui/DepositResourcePage.tsx'))
const DepositSpecifiedResourcePage = lazy(() => import('./pages/DepositSpecifiedResourcePage/ui/DepositSpecifiedResourcePage.tsx'))
const WithdrawSpecifiedResourcePage = lazy(
  () => import('./pages/WithdrawSpecifiedResourcePage/ui/WithdrawSpecifiedResourcePage.tsx'),
)
const CreateTaskPage = lazy(() => import('./pages/CreateTaskPage/ui/CreateTaskPage.tsx'))
const AnnouncementsPage = lazy(() => import('./pages/AnnouncementsPage/ui/AnnouncementsPage.tsx'))
const CreateAnnouncementPage = lazy(() => import('./pages/CreateAnnouncementPage/ui/CreateAnnouncementPage.tsx'))
const AnnouncementOverviewPage = lazy(
  () => import('./pages/AnnouncementOverviewPage/ui/AnnouncementOverviewPage.tsx'),
)
const EditAnnouncementPage = lazy(
  () => import('./pages/EditAnnouncementPage/ui/EditAnnouncementPage.tsx'),
)
const TaskDepositPage = lazy(() => import('./pages/TaskDepositPage/ui/TaskDepositPage.tsx'))
const TaskOverviewPage = lazy(() => import('./pages/TaskOverviewPage/ui/TaskOverviewPage.tsx'))
const EditTaskPage = lazy(() => import('./pages/EditTaskPage/ui/EditTaskPage.tsx'))

function withSuspense(node: ReactNode) {
  return <Suspense fallback={null}>{node}</Suspense>
}

function App() {
  return (
    <Routes>
      <Route path="login" element={withSuspense(<LoginPage />)} />
      <Route element={<AuthGate />}>
        <Route element={<AppLayout sidebar={<Sidebar />} header={<AppHeader />} />}>
          <Route index element={withSuspense(<OverviewPage />)} />
          <Route path="projects" element={withSuspense(<ProjectsPage />)} />
          <Route path="projects/create" element={withSuspense(<CreateProjectPage />)} />
          <Route path="projects/:id" element={withSuspense(<ProjectOverviewPage />)} />
          <Route path="projects/:id/edit" element={withSuspense(<EditProjectPage />)} />
          <Route path="stockpiles" element={withSuspense(<StockpilesPage />)} />
          <Route path="tasks" element={withSuspense(<TasksPage />)} />
          <Route path="tasks/create" element={withSuspense(<CreateTaskPage />)} />
          <Route path="tasks/:id" element={withSuspense(<TaskOverviewPage />)} />
          <Route path="tasks/:id/edit" element={withSuspense(<EditTaskPage />)} />
          <Route path="tasks/:id/deposit" element={withSuspense(<TaskDepositPage />)} />
          <Route path="announcements" element={withSuspense(<AnnouncementsPage />)} />
          <Route path="announcements/create" element={withSuspense(<CreateAnnouncementPage />)} />
          <Route
            path="announcements/:id"
            element={withSuspense(<AnnouncementOverviewPage />)}
          />
          <Route
            path="announcements/:id/edit"
            element={withSuspense(<EditAnnouncementPage />)}
          />
          <Route path="stockpiles/create" element={withSuspense(<CreateStockpilePage />)} />
          <Route path="stockpiles/:id" element={withSuspense(<StockpileOverviewPage />)} />
          <Route path="stockpiles/:id/deposit" element={withSuspense(<DepositResourcePage />)} />
          <Route
            path="stockpiles/:id/deposit/:item_id"
            element={withSuspense(<DepositSpecifiedResourcePage />)}
          />
          <Route
            path="stockpiles/:id/withdraw/:item_id"
            element={withSuspense(<WithdrawSpecifiedResourcePage />)}
          />
          <Route path="*" element={<NotFoundPage />} />
        </Route>
      </Route>
    </Routes>
  )
}

export default App

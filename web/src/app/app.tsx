import { Route, Routes } from 'react-router-dom'
import { ControlPage } from '@/pages/control'
import { ViewerPage } from '@/pages/viewer'
import { AppLayout } from './layout/app-layout'

export function App() {
  return (
    <Routes>
      <Route element={<AppLayout />}>
        <Route index element={<ViewerPage />} />
        <Route path="control" element={<ControlPage />} />
        <Route path="*" element={<ViewerPage />} />
      </Route>
    </Routes>
  )
}
